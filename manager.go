package licensing

import (
	"context"
	"crypto/ed25519"
	"errors"
	"strings"
	"sync"
	"time"
)

// ErrOlder is returned by Manager.Activate for a licence issued before the
// stored one. Licences only move forward.
var ErrOlder = errors.New("license is older than the active one")

// cacheTTL is how long Manager.Status reuses a result.
const cacheTTL = time.Minute

// Record is what an application stores for licensing, one per database.
type Record struct {
	License  string    // the active licence file's text; "" = none
	Trial    *Trial    // nil = no trial was recorded yet
	LastSeen time.Time // the clock mark: the latest time the app has seen
}

// Store keeps the Record in the application's database. Times need a precision
// of a second. An empty database is a zero Record, not an error.
type Store interface {
	Load(ctx context.Context) (Record, error)
	// Update loads the Record, calls edit and saves the result, all in one
	// transaction. An error of edit is returned as it is and nothing is
	// saved. edit may run again if the transaction is retried.
	Update(ctx context.Context, edit func(*Record) error) error
}

// Options configure a Manager.
type Options struct {
	Product *Product
	Store   Store
	// Keys are the base64 public keys a licence may be signed with, as linked
	// into the build: the main key, then others such as a licence server's or
	// a backup key. A blank main key turns licensing off; other blanks are
	// ignored.
	Keys []string
	// BuildDate is the release date of the build (YYYY-MM-DD) or "".
	BuildDate string
	// Now and Fingerprint replace the clock and this machine's fingerprint.
	Now         func() time.Time
	Fingerprint func() string
}

// Manager keeps an application's licensing state: it starts the trial, moves
// the clock mark, activates licences and evaluates the Status. It is safe for
// concurrent use.
type Manager struct {
	o    Options
	keys []ed25519.PublicKey

	mu     sync.Mutex
	cached *Status
	at     time.Time
	gen    int // counts Forget calls: a Status read before one is not cached
}

// NewManager returns a Manager. A malformed key is an error: do not start the
// application then, or a build with a typing mistake runs without licensing.
func NewManager(o Options) (*Manager, error) {
	if o.Product == nil || o.Store == nil {
		return nil, errors.New("licensing: Options need a Product and a Store")
	}
	if o.BuildDate != "" {
		if _, err := time.Parse(DateLayout, o.BuildDate); err != nil {
			return nil, errors.New("licensing: Options.BuildDate must be YYYY-MM-DD")
		}
	}
	main, others := "", []string(nil)
	if len(o.Keys) > 0 {
		main, others = o.Keys[0], o.Keys[1:]
	}
	keys, err := DecodeKeys(main, others...)
	if err != nil && err != ErrNoKey {
		return nil, err
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.Fingerprint == nil {
		o.Fingerprint = o.Product.Fingerprint
	}
	return &Manager{o: o, keys: keys}, nil
}

// Enabled reports whether the build enforces licensing. When it does not,
// Status is StateDisabled and the other methods do nothing.
func (m *Manager) Enabled() bool { return len(m.keys) > 0 }

// EnsureTrial records the trial if there is no record yet; call it on every
// start. start says when the trial began and is only asked then: the present
// for a new database. For a database already in use its record was removed, so
// return an earlier time, such as when the first user was created. A nil start
// is the present. started reports whether a trial was recorded.
func (m *Manager) EnsureTrial(ctx context.Context, start func(context.Context) (time.Time, error)) (started bool, err error) {
	if !m.Enabled() {
		return false, nil
	}
	rec, err := m.o.Store.Load(ctx)
	if err != nil || rec.Trial != nil {
		return false, err
	}
	at := m.o.Now()
	if start != nil {
		if at, err = start(ctx); err != nil {
			return false, err
		}
	}
	err = m.o.Store.Update(ctx, func(r *Record) error {
		if started = r.Trial == nil; started {
			t := m.o.Product.NewTrial(at)
			r.Trial = &t
		}
		return nil
	})
	m.Forget()
	return started && err == nil, err
}

// Touch moves the clock mark to the present, never backwards. Call it at start
// and about every hour.
func (m *Manager) Touch(ctx context.Context) error {
	if !m.Enabled() {
		return nil
	}
	now := m.o.Now().UTC().Truncate(time.Second)
	err := m.o.Store.Update(ctx, func(r *Record) error {
		if now.After(r.LastSeen) {
			r.LastSeen = now
		}
		return nil
	})
	m.Forget()
	return err
}

// Status returns the current state, at most a minute old. On an error, refuse
// what a read-only application would. Callers share what the Status points to,
// such as the License: do not change it.
func (m *Manager) Status(ctx context.Context) (Status, error) {
	in := Input{Enabled: m.Enabled(), BuildDate: m.o.BuildDate}
	if !in.Enabled {
		in.Fingerprint = m.o.Fingerprint()
		return m.o.Product.Evaluate(in), nil
	}
	in.Now = m.o.Now()
	m.mu.Lock()
	if m.cached != nil {
		if d := in.Now.Sub(m.at); d >= 0 && d < cacheTTL {
			st := *m.cached
			m.mu.Unlock()
			return st, nil
		}
	}
	gen := m.gen
	m.mu.Unlock() // never held while the store works: it may wait for a connection

	rec, err := m.o.Store.Load(ctx)
	if err != nil {
		return Status{}, err
	}
	in.Fingerprint, in.Trial, in.LastSeen = m.o.Fingerprint(), rec.Trial, rec.LastSeen
	if text := strings.TrimSpace(rec.License); text != "" {
		in.License, in.LicenseErr = m.o.Product.Verify([]byte(text), m.keys...)
		if in.LicenseErr != nil {
			_, in.License, _ = m.o.Product.Parse([]byte(text)) // shown, not in effect
		}
	}
	st := m.o.Product.Evaluate(in)
	m.mu.Lock()
	if gen == m.gen {
		m.cached, m.at = &st, in.Now
	}
	m.mu.Unlock()
	return st, nil
}

// Forget drops the cached Status, for an application that changed the stored
// Record itself.
func (m *Manager) Forget() {
	m.mu.Lock()
	m.cached = nil
	m.gen++
	m.mu.Unlock()
}

// Activate verifies a licence file for this machine and stores it. It returns
// ErrNoKey, ErrMalformed (maybe wrapped), ErrSignature, ErrProduct,
// ErrWrongMachine, ErrOlder or an error of the Store.
//
// A first licence, or one issued after the stored one, also corrects the clock
// mark, because its issue time is the seller's: a mark more than ClockSlack
// after it, left by a clock once set far ahead, moves back to the issue time.
// The stored licence again changes nothing, so this cannot be repeated to gain
// time.
func (m *Manager) Activate(ctx context.Context, text string) (*Payload, error) {
	if !m.Enabled() {
		return nil, ErrNoKey
	}
	text = strings.TrimSpace(text)
	p, err := m.o.Product.Verify([]byte(text), m.keys...)
	if err != nil {
		return nil, err
	}
	if !m.o.Product.matches(p, m.o.Fingerprint()) {
		return nil, ErrWrongMachine
	}
	issued := p.IssuedAt.UTC().Truncate(time.Second)
	err = m.o.Store.Update(ctx, func(r *Record) error {
		var before time.Time
		stored := false
		if t := strings.TrimSpace(r.License); t != "" {
			if _, old, err := m.o.Product.Parse([]byte(t)); err == nil {
				before, stored = old.IssuedAt.UTC().Truncate(time.Second), true
			}
		}
		if stored && issued.Before(before) {
			return ErrOlder
		}
		if !p.IssuedAt.IsZero() && (!stored || issued.After(before)) {
			r.LastSeen = correctMark(issued, r.LastSeen)
		}
		r.License = text
		return nil
	})
	m.Forget()
	if err != nil {
		return nil, err
	}
	return p, nil
}

// correctMark is the clock mark after a newer licence: the later of the two,
// unless mark is more than ClockSlack after issued.
func correctMark(issued, mark time.Time) time.Time {
	if mark.After(issued) && !mark.After(issued.Add(ClockSlack)) {
		return mark
	}
	return issued
}
