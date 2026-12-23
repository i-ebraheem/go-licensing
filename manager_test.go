package licensing

import (
	"context"
	"encoding/base64"
	"errors"
	"sync"
	"testing"
	"time"
)

type memStore struct {
	mu   sync.Mutex
	rec  Record
	err  error
	load func() // runs after a Load has read the record
}

func (s *memStore) Load(context.Context) (Record, error) {
	s.mu.Lock()
	rec, err, hook := s.rec, s.err, s.load
	s.mu.Unlock()
	if hook != nil {
		hook()
	}
	return rec, err
}

func (s *memStore) Update(_ context.Context, edit func(*Record) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.err != nil {
		return s.err
	}
	rec := s.rec
	if err := edit(&rec); err != nil {
		return err
	}
	s.rec = rec
	return nil
}

type env struct {
	*Manager
	t     *testing.T
	store *memStore
	now   time.Time
}

func newEnv(t *testing.T, pr *Product) *env {
	t.Helper()
	e := &env{t: t, store: &memStore{}, now: day("2026-01-01")}
	_, pub := key(1)
	_, backup := key(2)
	m, err := NewManager(Options{Product: pr, Store: e.store, Fingerprint: func() string { return appFP },
		Keys: []string{base64.StdEncoding.EncodeToString(pub), "", base64.StdEncoding.EncodeToString(backup)},
		Now:  func() time.Time { return e.now }})
	if err != nil {
		t.Fatal(err)
	}
	e.Manager = m
	return e
}

func (e *env) status() Status {
	e.t.Helper()
	st, err := e.Status(context.Background())
	if err != nil {
		e.t.Fatal(err)
	}
	return st
}

func (e *env) touchAt(now time.Time) {
	e.t.Helper()
	e.now = now
	if err := e.Touch(context.Background()); err != nil {
		e.t.Fatal(err)
	}
}

func (e *env) trial() {
	e.t.Helper()
	if ok, err := e.EnsureTrial(context.Background(), nil); !ok || err != nil {
		e.t.Fatalf("EnsureTrial: %v %v", ok, err)
	}
}

func licenceBy(t *testing.T, seed byte, issued time.Time, edit func(*Payload)) string {
	t.Helper()
	priv, _ := key(seed)
	p := sample()
	p.IssuedAt, p.Fingerprints = issued, []string{appFP}
	if edit != nil {
		edit(&p)
	}
	b, err := app.Sign(priv, p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestNewManager(t *testing.T) {
	if _, err := NewManager(Options{Product: app}); err == nil {
		t.Error("no store accepted")
	}
	for _, o := range []Options{{Keys: []string{"typo"}}, {BuildDate: "1/2/2026"}} {
		o.Product, o.Store = app, &memStore{}
		if _, err := NewManager(o); err == nil {
			t.Errorf("%+v accepted", o)
		}
	}
	// No key: licensing is off and the store is never used.
	m, err := NewManager(Options{Product: app, Store: &memStore{err: errors.New("used")}, Keys: []string{" "}})
	if err != nil || m.Enabled() {
		t.Fatalf("no key: %v", err)
	}
	ctx := context.Background()
	if st, err := m.Status(ctx); err != nil || st.State != StateDisabled {
		t.Errorf("Status: %v %v", st.State, err)
	}
	if ok, err := m.EnsureTrial(ctx, nil); ok || err != nil {
		t.Errorf("EnsureTrial: %v %v", ok, err)
	}
	if err := m.Touch(ctx); err != nil {
		t.Errorf("Touch: %v", err)
	}
	if _, err := m.Activate(ctx, "x"); err != ErrNoKey {
		t.Errorf("Activate: %v", err)
	}
}

func TestManagerTrial(t *testing.T) {
	e := newEnv(t, app)
	e.trial()
	first := *e.store.rec.Trial
	if ok, err := e.EnsureTrial(context.Background(), func(context.Context) (time.Time, error) {
		t.Error("start asked for a recorded trial")
		return time.Time{}, nil
	}); ok || err != nil || *e.store.rec.Trial != first {
		t.Fatalf("second EnsureTrial: %v %v", ok, err)
	}
	if st := e.status(); st.State != StateTrial || *st.DaysLeft != 14 {
		t.Fatalf("trial: %+v", st)
	}
	// The record was removed: the trial counts from the time start gives.
	e.store.rec.Trial = nil
	if ok, err := e.EnsureTrial(context.Background(), func(context.Context) (time.Time, error) {
		return e.now.AddDate(0, 0, -14), nil
	}); !ok || err != nil {
		t.Fatalf("EnsureTrial: %v %v", ok, err)
	}
	if st := e.status(); st.State != StateTrialExpired || !st.ReadOnly || st.TrialTampered {
		t.Fatalf("removed record: %+v", st)
	}
	e.store.rec.Trial = nil
	boom := errors.New("boom")
	if ok, err := e.EnsureTrial(context.Background(), func(context.Context) (time.Time, error) { return time.Time{}, boom }); ok || err != boom || e.store.rec.Trial != nil {
		t.Fatalf("start failed: %v %v", ok, err)
	}
}

func TestManagerClock(t *testing.T) {
	e := newEnv(t, app)
	start := e.now
	e.trial()
	e.touchAt(start.AddDate(0, 0, 13))
	e.touchAt(start) // set back: the mark stays
	if !e.store.rec.LastSeen.Equal(start.AddDate(0, 0, 13)) {
		t.Fatalf("mark %v", e.store.rec.LastSeen)
	}
	if st := e.status(); st.State != StateTrial || *st.DaysLeft != 1 || !st.ReadOnly || !st.ClockBack {
		t.Errorf("%+v", st)
	}
}

func TestManagerActivate(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t, app)
	e.trial()
	now := e.now
	first := licenceBy(t, 1, now.Add(300*time.Millisecond), nil)
	for name, c := range map[string]struct {
		text string
		want error
	}{
		"junk":      {"junk", ErrMalformed},
		"other key": {licenceBy(t, 3, now, nil), ErrSignature},
		"other PC":  {licenceBy(t, 1, now, func(p *Payload) { p.Fingerprints = []string{"AAAAA-BBBBB-CCCCC-DDDDD"} }), ErrWrongMachine},
	} {
		if _, err := e.Activate(ctx, c.text); !errors.Is(err, c.want) {
			t.Errorf("%s: %v, want %v", name, err, c.want)
		}
	}
	if e.store.rec.License != "" || !e.store.rec.LastSeen.IsZero() {
		t.Fatalf("a refused licence changed the record: %+v", e.store.rec)
	}
	if st := e.status(); st.State != StateTrial {
		t.Fatal(st.State)
	}
	if p, err := e.Activate(ctx, "\n"+first+"\n"); err != nil || p.ID != "L-1" {
		t.Fatalf("Activate: %v", err)
	}
	if st := e.status(); st.State != StateLicensed { // not the cached trial
		t.Fatal(st.State)
	}

	// The clock is ten years ahead for a while.
	e.touchAt(now.AddDate(10, 0, 0))
	e.now = now
	if st := e.status(); !st.ClockBack {
		t.Fatalf("after the mistake: %+v", st)
	}
	// The same licence, or an older one, does not correct the mark.
	if _, err := e.Activate(ctx, first); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Activate(ctx, licenceBy(t, 1, now.Add(-time.Hour), nil)); err != ErrOlder {
		t.Fatalf("older: %v", err)
	}
	if st := e.status(); !st.ClockBack {
		t.Fatalf("mark corrected without a newer licence: %+v", st)
	}
	// A newer one does, here signed with the backup key.
	newer := now.Add(2 * time.Second)
	if _, err := e.Activate(ctx, licenceBy(t, 2, newer, nil)); err != nil {
		t.Fatal(err)
	}
	if st := e.status(); st.ClockBack || st.ReadOnly || !e.store.rec.LastSeen.Equal(newer) {
		t.Fatalf("after a newer licence: %+v, mark %v", st, e.store.rec.LastSeen)
	}
}

func TestCorrectMark(t *testing.T) {
	issued := day("2026-12-13")
	for _, c := range []struct{ mark, want time.Time }{
		{time.Time{}, issued},
		{issued.Add(-time.Hour), issued},
		{issued.Add(3 * time.Hour), issued.Add(3 * time.Hour)},
		{issued.AddDate(10, 0, 0), issued},
	} {
		if got := correctMark(issued, c.mark); !got.Equal(c.want) {
			t.Errorf("correctMark(%v) = %v, want %v", c.mark, got, c.want)
		}
	}
}

// A licence that no longer verifies is shown but not in effect.
func TestManagerBrokenLicence(t *testing.T) {
	e := newEnv(t, app)
	e.trial()
	e.store.rec.License = licenceBy(t, 3, e.now, nil)
	if st := e.status(); st.State != StateTrial || st.LicenseError != "signature" || st.License == nil {
		t.Fatalf("%+v", st)
	}
}

func TestManagerCache(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t, app)
	e.trial()
	e.status()
	e.store.err = errors.New("database down")
	if st := e.status(); st.State != StateTrial { // cached
		t.Fatal(st.State)
	}
	e.now = e.now.Add(cacheTTL)
	if _, err := e.Status(ctx); err == nil {
		t.Fatal("store error hidden after the cache expired")
	}
	e.store.err = nil

	// A Status that read the record before an activation must not be cached
	// after it.
	text := licenceBy(t, 1, e.now, nil)
	e.store.load = func() {
		e.store.load = nil
		if _, err := e.Activate(ctx, text); err != nil {
			t.Error(err)
		}
	}
	e.Forget()
	e.status()
	if st := e.status(); st.State != StateLicensed {
		t.Fatalf("stale status cached: %s", st.State)
	}
}

func TestManagerConcurrent(t *testing.T) {
	e := newEnv(t, app)
	text := licenceBy(t, 1, e.now, nil)
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			ctx := context.Background()
			_, err1 := e.EnsureTrial(ctx, nil)
			_, err2 := e.Activate(ctx, text)
			_, err3 := e.Status(ctx)
			if err := errors.Join(err1, err2, err3, e.Touch(ctx)); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if st := e.status(); st.State != StateLicensed || e.store.rec.Trial == nil {
		t.Fatalf("%+v", st)
	}
}
