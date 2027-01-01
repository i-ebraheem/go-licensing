package licensing

import (
	"testing"
	"time"
	_ "time/tzdata" // Windows may have no list of time zones
)

func TestEvaluateLicence(t *testing.T) {
	perpetual, sub, tied := sample(), sample(), sample()
	sub.ExpiresAt = "2026-06-30"
	tied.Fingerprints = []string{appFP}
	old := app.NewTrial(day("2025-01-01"))
	for _, c := range []struct {
		name       string
		lic        Payload
		now, build string
		fp         string
		want       State
		readOnly   bool
	}{
		{"perpetual, build inside support", perpetual, "2028-05-01", "2026-12-01", appFP, StateLicensed, false},
		{"perpetual, build on support day", perpetual, "2028-05-01", "2027-01-01", appFP, StateLicensed, false},
		{"perpetual, newer build", perpetual, "2027-03-01", "2027-02-01", appFP, StateSupportExpired, true},
		{"perpetual, no build date", perpetual, "2030-01-01", "", appFP, StateLicensed, false},
		{"subscription, last day", sub, "2026-06-30", "2026-01-01", appFP, StateLicensed, false},
		{"subscription, over", sub, "2026-07-01", "2026-01-01", appFP, StateExpired, true},
		{"bound, same machine", tied, "2026-03-01", "", appFP, StateLicensed, false},
		{"bound, other machine", tied, "2026-03-01", "", app.HashMachineID("machine-b"), StateTrialExpired, true},
	} {
		st := app.Evaluate(Input{Enabled: true, License: &c.lic, Trial: &old, Now: day(c.now), BuildDate: c.build, Fingerprint: c.fp})
		if st.State != c.want || st.ReadOnly != c.readOnly {
			t.Errorf("%s: got %s/%v want %s/%v", c.name, st.State, st.ReadOnly, c.want, c.readOnly)
		}
	}
	st := app.Evaluate(Input{Enabled: true, License: &sub, Now: day("2026-06-25")})
	if st.DaysLeft == nil || *st.DaysLeft != 5 {
		t.Errorf("days left = %v", st.DaysLeft)
	}
	// The trial applies while it lasts when the licence is for another machine.
	tr := app.NewTrial(day("2026-03-01"))
	st = app.Evaluate(Input{Enabled: true, License: &tied, Trial: &tr, Now: day("2026-03-05"), Fingerprint: app.HashMachineID("machine-b")})
	if st.State != StateTrial || st.LicenseError != "machine" || st.License == nil {
		t.Errorf("mismatch during trial = %+v", st)
	}
}

func TestEvaluateTrial(t *testing.T) {
	start := time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)
	tr := app.NewTrial(start)
	if !app.TrialValid(tr) || app.TrialValid(Trial{}) || New(config("other")).TrialValid(tr) {
		t.Fatal("TrialValid")
	}
	moved := tr
	moved.StartedAt = start.AddDate(0, 0, 10)
	for _, c := range []struct {
		name     string
		trial    *Trial
		now      time.Time
		state    State
		daysLeft int // -1: none
		tampered bool
	}{
		{"first day", &tr, start.Add(time.Hour), StateTrial, 14, false},
		{"last day", &tr, start.AddDate(0, 0, 14).Add(-time.Hour), StateTrial, 1, false},
		{"over", &tr, start.AddDate(0, 0, 14), StateTrialExpired, -1, false},
		{"no record", nil, start, StateTrial, 14, false},
		{"start moved", &moved, start.AddDate(0, 0, 11), StateTrialExpired, -1, true},
		{"start a day ahead", &tr, start.AddDate(0, 0, -1), StateTrial, 15, false},
		{"start in the future", &tr, start.AddDate(0, 0, -1).Add(-time.Second), StateTrialExpired, -1, true},
		{"start moved, a year later", &moved, start.AddDate(1, 0, 0), StateTrialExpired, -1, true},
	} {
		st := app.Evaluate(Input{Enabled: true, Trial: c.trial, Now: c.now})
		left := -1
		if st.DaysLeft != nil {
			left = *st.DaysLeft
		}
		if st.State != c.state || left != c.daysLeft || st.TrialTampered != c.tampered || st.ReadOnly != (c.state == StateTrialExpired) {
			t.Errorf("%s: %+v, %d days left", c.name, st, left)
		}
		if c.tampered && (st.ExportOnly || st.ExportOnlyFrom != nil) {
			t.Errorf("%s: a tampered trial must never be export-only", c.name)
		}
	}
	// A broken licence file does not stop the trial.
	st := app.Evaluate(Input{Enabled: true, LicenseErr: ErrSignature, Trial: &tr, Now: start})
	if st.State != StateTrial || st.LicenseError != "signature" {
		t.Errorf("bad licence during trial = %+v", st)
	}
}

// A database may return the start in local time. The clocks there go forward
// during this trial, which still lasts 14 times 24 hours.
func TestTrialAcrossDaylightSaving(t *testing.T) {
	zone, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal(err)
	}
	tr := app.NewTrial(time.Date(2026, 3, 20, 9, 0, 0, 0, time.UTC))
	tr.StartedAt = tr.StartedAt.In(zone)
	ends := app.TrialEnds(tr)
	if d := ends.Sub(tr.StartedAt); d != 14*24*time.Hour || ends.Location() != zone {
		t.Errorf("trial of %v, ends %v", d, ends)
	}
}

func TestExportOnlyStage(t *testing.T) {
	tr := app.NewTrial(day("2026-01-01")) // ends 15 January 12:00
	sub, life := sample(), sample()
	sub.SupportUntil, sub.ExpiresAt = "2026-03-31", "2026-03-31"
	life.SupportUntil = "2026-01-01"
	c := config("app")
	c.ReadOnlyDays = 0
	never := New(c)
	for _, c := range []struct {
		name             string
		pr               *Product
		lic              *Payload
		now              string
		state            State
		readOnly, export bool
	}{
		{"trial", app, nil, "2026-01-14", StateTrial, false, false},
		{"trial over", app, nil, "2026-01-28", StateTrialExpired, true, false},
		{"trial long over", app, nil, "2026-01-30", StateTrialExpired, true, true},
		{"subscription", app, &sub, "2026-03-31", StateLicensed, false, false},
		{"subscription over", app, &sub, "2026-04-14", StateExpired, true, false},
		{"subscription long over", app, &sub, "2026-04-15", StateExpired, true, true},
		{"newer build", app, &life, "2030-01-01", StateSupportExpired, true, false},
		{"no export stage, trial", never, nil, "2030-01-01", StateTrialExpired, true, false},
		{"no export stage, subscription", never, &sub, "2030-01-01", StateExpired, true, false},
	} {
		st := c.pr.Evaluate(Input{Enabled: true, License: c.lic, Trial: &tr, Now: day(c.now), BuildDate: "2026-02-01"})
		if st.State != c.state || st.ReadOnly != c.readOnly || st.ExportOnly != c.export {
			t.Errorf("%s: got %s ro=%v export=%v", c.name, st.State, st.ReadOnly, st.ExportOnly)
		}
		if (c.pr == never || c.lic == &life) && st.ExportOnlyFrom != nil {
			t.Errorf("%s: export-only from %v", c.name, st.ExportOnlyFrom)
		}
	}
}

// A Now before LastSeen counts as LastSeen; more than ClockSlack before it
// also makes any state read-only.
func TestEvaluateClockBack(t *testing.T) {
	start := day("2026-01-01")
	tr := app.NewTrial(start)
	seen := start.AddDate(0, 0, 13)
	for _, c := range []struct {
		now  time.Time
		back bool
	}{{seen.Add(time.Hour), false}, {seen.Add(-ClockSlack), false}, {seen.Add(-ClockSlack - time.Second), true}, {start, true}} {
		st := app.Evaluate(Input{Enabled: true, Trial: &tr, Now: c.now, LastSeen: seen})
		if st.ClockBack != c.back || st.ReadOnly != c.back || (st.LastSeen != nil) != c.back || st.State != StateTrial || *st.DaysLeft != 1 {
			t.Errorf("now %v: %+v", c.now, st)
		}
	}
	// Setting the clock back never revives an expired licence.
	sub := sample()
	sub.ExpiresAt = "2026-06-30"
	st := app.Evaluate(Input{Enabled: true, License: &sub, Now: day("2026-05-01"), LastSeen: day("2026-07-02")})
	if st.State != StateExpired || !st.ReadOnly || !st.ClockBack {
		t.Errorf("expired, clock back: %+v", st)
	}
	st = app.Evaluate(Input{Now: start, LastSeen: seen})
	if st.State != StateDisabled || st.ClockBack || st.ReadOnly {
		t.Errorf("disabled: %+v", st)
	}
}
