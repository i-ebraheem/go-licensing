package licensing

import (
	"errors"
	"math"
	"time"
)

// State is the licensing state shown to users and used by the write guard.
type State string

const (
	StateDisabled       State = "disabled"        // no public key embedded (dev build)
	StateLicensed       State = "licensed"        // valid licence
	StateTrial          State = "trial"           // trial running
	StateTrialExpired   State = "trial_expired"   // trial over (or its record was tampered with), no valid licence
	StateExpired        State = "expired"         // subscription licence past expires_at
	StateSupportExpired State = "support_expired" // this build was released after support_until
)

// Status is the evaluated licensing state.
type Status struct {
	State    State `json:"state"`
	ReadOnly bool  `json:"read_only"`
	// ExportOnly: the read-only period is over too; only the licence page,
	// export and backup work until a licence is activated.
	ExportOnly bool `json:"export_only"`
	// ExportOnlyFrom is when a read-only state turns export-only (nil when
	// it never does: a tampered trial, a build newer than the licence, or a
	// product without Config.ReadOnlyDays).
	ExportOnlyFrom *time.Time `json:"export_only_from,omitempty"`
	// DaysLeft is set for a running trial and for a subscription licence
	// (days until expires_at; 0 is the last day).
	DaysLeft  *int       `json:"days_left,omitempty"`
	TrialEnds *time.Time `json:"trial_ends,omitempty"`
	// TrialTampered is set when the stored trial record failed its check, or
	// starts more than ClockSlack in the future.
	TrialTampered bool `json:"trial_tampered,omitempty"`
	// ClockBack: the PC's clock is more than ClockSlack behind the latest
	// time the app has seen. The app is read-only until the clock is right
	// (the state itself is evaluated at that latest time).
	ClockBack bool `json:"clock_back,omitempty"`
	// LastSeen is that latest time, set with ClockBack.
	LastSeen *time.Time `json:"last_seen,omitempty"`
	License  *Payload   `json:"license,omitempty"`
	// LicenseError explains why a stored licence is not in effect
	// ("signature", "machine", "malformed", "product").
	LicenseError string `json:"license_error,omitempty"`
	Fingerprint  string `json:"fingerprint"`
	BuildDate    string `json:"build_date,omitempty"`
}

// HasFeature reports whether a feature is available. Without a licence in effect
// (development build, trial) every feature is; with one, those it includes, also
// after it expires. It says nothing about ReadOnly: check that too.
func (st Status) HasFeature(name string) bool {
	switch st.State {
	case StateLicensed, StateExpired, StateSupportExpired:
		return st.License != nil && st.License.HasFeature(name)
	}
	return true
}

// Input collects everything Evaluate needs, so it stays a pure function.
type Input struct {
	Enabled    bool
	License    *Payload // verified licence, or nil
	LicenseErr error    // why the stored licence failed verification, if any
	Trial      *Trial   // nil means no record (treated as starting now)
	Now        time.Time
	// LastSeen is the latest time the app has seen (the stored clock mark;
	// zero: none). A Now before it counts as LastSeen, so setting the clock
	// back never stretches a trial or a licence, and a Now more than
	// ClockSlack before it makes the status read-only (ClockBack).
	LastSeen    time.Time
	BuildDate   string // YYYY-MM-DD or ""
	Fingerprint string
}

// ErrorCode maps a verification error to a short code for the UI.
func ErrorCode(err error) string {
	switch {
	case err == nil:
		return ""
	case errors.Is(err, ErrSignature):
		return "signature"
	case errors.Is(err, ErrWrongMachine):
		return "machine"
	case errors.Is(err, ErrProduct):
		return "product"
	default:
		return "malformed"
	}
}

// Evaluate decides the licensing state. Rules:
//   - no key embedded: disabled, never read-only;
//   - a valid licence bound to another machine is ignored (falls back to trial);
//   - a subscription past expires_at: expired, read-only, export-only
//     ReadOnlyDays after it ended;
//   - a build released after support_until: support_expired, read-only;
//   - otherwise licensed;
//   - without a licence in effect: trial for TrialDays from its start, then
//     trial_expired (read-only, export-only ReadOnlyDays later). A record
//     that was tampered with, or starts in the future, counts as expired
//     (read-only, no later stage);
//   - all of the above at max(Now, LastSeen); a Now more than ClockSlack
//     before LastSeen also makes any state read-only (ClockBack).
func (pr *Product) Evaluate(in Input) Status {
	if !in.Enabled {
		return Status{State: StateDisabled, Fingerprint: in.Fingerprint, BuildDate: in.BuildDate}
	}
	back := !in.LastSeen.IsZero() && in.LastSeen.Sub(in.Now) > ClockSlack
	if in.LastSeen.After(in.Now) {
		in.Now = in.LastSeen.In(in.Now.Location())
	}
	st := pr.evaluate(in)
	if back {
		seen := in.LastSeen
		st.ClockBack, st.ReadOnly, st.LastSeen = true, true, &seen
	}
	return st
}

func (pr *Product) evaluate(in Input) Status {
	st := Status{Fingerprint: in.Fingerprint, BuildDate: in.BuildDate}
	lerr := in.LicenseErr
	if in.License != nil && lerr == nil && !pr.matches(in.License, in.Fingerprint) {
		lerr = ErrWrongMachine
	}
	st.LicenseError = ErrorCode(lerr)
	today := in.Now.Format(DateLayout)

	if in.License != nil && lerr == nil {
		p := in.License
		st.License = p
		switch {
		case p.ExpiresAt != "" && today > p.ExpiresAt:
			st.State, st.ReadOnly = StateExpired, true
			end, _ := time.ParseInLocation(DateLayout, p.ExpiresAt, in.Now.Location())
			pr.exportStage(&st, end.AddDate(0, 0, 1), in.Now)
		case in.BuildDate != "" && in.BuildDate > p.SupportUntil:
			st.State, st.ReadOnly = StateSupportExpired, true
		default:
			st.State = StateLicensed
		}
		if p.ExpiresAt != "" && st.State != StateExpired {
			d := daysBetween(today, p.ExpiresAt)
			st.DaysLeft = &d
		}
		return st
	}
	if in.License != nil {
		st.License = in.License // shown for diagnosis, not in effect
	}

	tr := in.Trial
	if tr == nil {
		t := pr.NewTrial(in.Now)
		tr = &t
	}
	ends := pr.TrialEnds(*tr)
	st.TrialEnds = &ends
	// A start in the future is as wrong as a broken MAC: it would be a trial
	// of any length.
	if !pr.TrialValid(*tr) || tr.StartedAt.Sub(in.Now) > ClockSlack {
		st.State, st.ReadOnly, st.TrialTampered = StateTrialExpired, true, true
		return st
	}
	if in.Now.Before(ends) {
		d := int(math.Ceil(ends.Sub(in.Now).Hours() / 24))
		st.State, st.DaysLeft = StateTrial, &d
		return st
	}
	st.State, st.ReadOnly = StateTrialExpired, true
	pr.exportStage(&st, ends, in.Now)
	return st
}

// exportStage sets the export-only date ReadOnlyDays after a read-only state
// began, and ExportOnly once it has passed. Without ReadOnlyDays there is none.
func (pr *Product) exportStage(st *Status, readOnlySince, now time.Time) {
	if pr.cfg.ReadOnlyDays == 0 {
		return
	}
	from := readOnlySince.AddDate(0, 0, pr.cfg.ReadOnlyDays)
	st.ExportOnlyFrom = &from
	st.ExportOnly = !now.Before(from)
}

// matches is Payload.MatchesMachine, but an unbound licence matches nothing
// when the product requires a machine.
func (pr *Product) matches(p *Payload, fp string) bool {
	return p.MatchesMachine(fp) && (p.Bound() || !pr.cfg.RequireMachine)
}

func daysBetween(from, to string) int {
	a, _ := time.Parse(DateLayout, from)
	b, _ := time.Parse(DateLayout, to)
	return int(math.Round(b.Sub(a).Hours() / 24))
}
