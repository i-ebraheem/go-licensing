package server

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/i-ebraheem/go-licensing"
	"github.com/i-ebraheem/go-licensing/online"
)

const pc1, pc2 = "AAAAA-AAAAA-AAAAA-AAAAA", "BBBBB-BBBBB-BBBBB-BBBBB"

var product = licensing.New(licensing.Config{Name: "app", Format: "app-license-1", SignContext: "app\n", FingerprintSalt: "f", TrialSalt: "t"})

func newServer(t *testing.T, list ...*Customer) (*Server, string) {
	t.Helper()
	s := &Server{Product: product, Key: ed25519.NewKeyFromSeed(bytes.Repeat([]byte{1}, 32)),
		Registry: Registry{filepath.Join(t.TempDir(), "customers.json")}}
	if err := s.Registry.Edit(func(l *Customers) error { *l = list; return nil }); err != nil {
		t.Fatal(err)
	}
	h := httptest.NewServer(s.Handler())
	t.Cleanup(h.Close)
	return s, h.URL
}

func customer() *Customer {
	return &Customer{Code: "AAAA-BBBB-CCCC-DDDD", LicenseID: "L-1", Company: "Example Co", Plan: "annual", Until: "2027-06-30",
		Machines: 1, Clients: 2, Features: []string{"sales"}}
}

func refused(t *testing.T, err error, status int, why Reason) {
	t.Helper()
	var se *online.ServerError
	if !errors.As(err, &se) || se.Status != status || se.Code != string(why) || se.Message == "" {
		t.Errorf("got %#v, want %d %s", err, status, why)
	}
}

func TestActivateAndRenew(t *testing.T) {
	ctx := context.Background()
	s, url := newServer(t, customer())
	a, b := online.Client{URL: url + "/", Fingerprint: pc1, Version: "v1"}, online.Client{URL: url, Fingerprint: pc2}

	_, err := a.Activate(ctx, "WRONG")
	refused(t, err, 404, UnknownCode)
	_, err = a.Activate(ctx, " ")
	refused(t, err, 404, UnknownCode)
	_, err = a.Renew(ctx, "")
	refused(t, err, 404, UnknownLicense)
	_, err = a.Renew(ctx, "L-1")
	refused(t, err, 403, NotRegistered)
	_, err = online.Client{URL: url, Fingerprint: "short"}.Activate(ctx, "AAAA-BBBB-CCCC-DDDD")
	refused(t, err, 400, BadRequest)

	text, err := a.Activate(ctx, "aaaa bbbb cccc dddd")
	if err != nil {
		t.Fatal(err)
	}
	p, err := product.Verify([]byte(text), s.Key.Public().(ed25519.PublicKey))
	if err != nil || p.ID != "L-1" || p.ExpiresAt != "2027-06-30" || p.Clients != 2 || !p.HasFeature("sales") || p.HasFeature("stock") ||
		!p.MatchesMachine(pc1) || p.MatchesMachine(pc2) {
		t.Fatalf("licence: %+v %v", p, err)
	}
	if _, err := a.Activate(ctx, "AAAA-BBBB-CCCC-DDDD"); err != nil {
		t.Errorf("same machine again: %v", err)
	}
	_, err = b.Activate(ctx, "AAAA-BBBB-CCCC-DDDD")
	refused(t, err, 409, Machines)

	// A payment recorded while the server runs reaches the next renewal.
	if err := s.Registry.Edit(func(l *Customers) error { l.ByCode("aaaabbbbccccdddd").Until = "2028-06-30"; return nil }); err != nil {
		t.Fatal(err)
	}
	text, err = a.Renew(ctx, "L-1")
	if err != nil {
		t.Fatal(err)
	}
	if _, p, _ := product.Parse([]byte(text)); p.ExpiresAt != "2028-06-30" {
		t.Errorf("renewed: %+v", p)
	}
	l, err := s.Registry.Load()
	if c := l.ByLicense("L-1"); err != nil || len(c.Fingerprints) != 1 || c.LastSeen.IsZero() {
		t.Errorf("stored: %+v %v", c, err)
	}
	if err := s.Registry.Edit(func(l *Customers) error { (*l)[0].Disabled = true; return nil }); err != nil {
		t.Fatal(err)
	}
	s.Message = func(r Reason) string { return "custom " + string(r) }
	_, err = a.Renew(ctx, "L-1")
	refused(t, err, 403, Disabled)
	if err.Error() != "custom disabled" {
		t.Errorf("message %q", err)
	}
}

func TestInternalErrors(t *testing.T) {
	c := customer()
	c.Plan = "weekly"
	s, url := newServer(t, c)
	var log []string
	s.Logf = func(f string, a ...any) { log = append(log, fmt.Sprintf(f, a...)) }
	a := online.Client{URL: url, Fingerprint: pc1}
	_, err := a.Activate(context.Background(), c.Code)
	refused(t, err, 500, Internal)
	os.WriteFile(s.Registry.Path, []byte("{broken"), 0o600)
	_, err = a.Activate(context.Background(), c.Code)
	refused(t, err, 500, Internal)
	if len(log) != 2 || strings.Contains(err.Error(), "customers.json") {
		t.Errorf("log %q, message %q", log, err)
	}
	if b, _ := os.ReadFile(s.Registry.Path); string(b) != "{broken" {
		t.Error("a damaged list was overwritten")
	}
}

func TestFailureLimit(t *testing.T) {
	s, _ := newServer(t, customer())
	now := time.Now()
	s.Now = func() time.Time { return now }
	h := s.Handler()
	try := func(addr, forwarded, code string) int {
		r := httptest.NewRequest("POST", "/v1/activate", strings.NewReader(`{"code":"`+code+`","fingerprint":"`+pc1+`"}`))
		r.RemoteAddr = addr
		if forwarded != "" {
			r.Header.Set("X-Forwarded-For", forwarded)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	const good = "AAAA-BBBB-CCCC-DDDD"
	for i := range maxFails {
		if c := try("127.0.0.1:1", "9.9.9.9, 1.1.1.1", "X"); c != 404 {
			t.Fatalf("try %d: %d", i, c)
		}
	}
	for _, c := range []struct {
		addr, forwarded string
		want            int
	}{
		{"127.0.0.1:1", "1.1.1.1", 429},
		{"127.0.0.1:1", "2.2.2.2", 200},
		{"1.1.1.1:5", "2.2.2.2", 429}, // the header counts only from a local proxy
		{"172.17.0.1:1", "1.1.1.1", 429},
		{"172.17.0.1:1", "2.2.2.2", 200},
		{"100.64.0.1:1", "1.1.1.1", 429},
		{"[fe80::1%eth0]:1", "1.1.1.1", 429},
		{"@", "1.1.1.1:443", 429}, // a proxy on a Unix socket
		{"@", "2.2.2.2", 200},
		{"[::ffff:1.1.1.1]:5", "", 429},
	} {
		if got := try(c.addr, c.forwarded, good); got != c.want {
			t.Errorf("%s via %q: %d, want %d", c.addr, c.forwarded, got, c.want)
		}
	}
	now = now.Add(failWindow)
	if got := try("1.1.1.1:5", "", good); got != 200 {
		t.Errorf("after the window: %d", got)
	}

	for i := range maxFails { // one customer may use every address of a /64
		try(fmt.Sprintf("[2001:db8:1:1::%x]:5", i+1), "", "X")
	}
	for addr, want := range map[string]int{"[2001:db8:1:1::ff]:5": 429, "[2001:db8:1:2::1]:5": 200} {
		if got := try(addr, "", good); got != want {
			t.Errorf("%s: %d, want %d", addr, got, want)
		}
	}

	for i := range 3 * maxAddrs {
		s.failed(fmt.Sprint(i))
	}
	if n := len(s.fails); n > maxAddrs {
		t.Errorf("counts %d addresses, want at most %d", n, maxAddrs)
	}
}

// Some editors save an invisible mark in front of the text.
func TestListSavedByAnEditor(t *testing.T) {
	r := Registry{filepath.Join(t.TempDir(), "customers.json")}
	if err := os.WriteFile(r.Path, []byte("\ufeff[{\"code\":\"A\"}]"), 0o600); err != nil {
		t.Fatal(err)
	}
	if l, err := r.Load(); err != nil || len(l) != 1 {
		t.Errorf("%d customers, %v", len(l), err)
	}
}

// The seller may add a machine to the list by hand, in any spelling.
func TestFingerprintTypedByHand(t *testing.T) {
	c := customer()
	c.Fingerprints = []string{"aaaaa aaaaa aaaaa aaaaa"}
	_, url := newServer(t, c)
	if _, err := (online.Client{URL: url, Fingerprint: pc1}).Renew(context.Background(), "L-1"); err != nil {
		t.Error(err)
	}
}

func TestClientOffline(t *testing.T) {
	_, url := newServer(t)
	for _, u := range []string{"", "http://127.0.0.1:1", url + "/nothing-here"} {
		if _, err := (online.Client{URL: u, Fingerprint: pc1}).Renew(context.Background(), "L-1"); !errors.Is(err, online.ErrOffline) {
			t.Errorf("%q: %v", u, err)
		}
	}
}

// JSON that is neither a licence nor a refusal comes from something else, such
// as a proxy in front of a stopped server. It says nothing about the licence.
func TestClientOtherAnswers(t *testing.T) {
	for _, c := range []struct {
		status  int
		body    string
		refusal bool
	}{
		{200, `{}`, false},
		{502, `{"message":"bad gateway"}`, false},
		{503, `<html>`, false},
		{403, `{"error":"suspended"}`, true}, // a server from before the codes
		{409, `{"code":"machines"}`, true},
	} {
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(c.status)
			io.WriteString(w, c.body)
		}))
		_, err := (online.Client{URL: ts.URL, Fingerprint: pc1}).Renew(context.Background(), "L-1")
		ts.Close()
		var refused *online.ServerError
		if errors.As(err, &refused) != c.refusal || errors.Is(err, online.ErrOffline) == c.refusal {
			t.Errorf("%d %s: %v", c.status, c.body, err)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := (online.Client{URL: "http://127.0.0.1:1"}).Renew(ctx, "L-1")
	if !errors.Is(err, online.ErrOffline) || !errors.Is(err, context.Canceled) {
		t.Errorf("cancelled: %v", err)
	}
	ctx, cancel = context.WithCancel(context.Background())
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"license":"`)
		w.(http.Flusher).Flush()
		cancel() // in the middle of the answer
		<-r.Context().Done()
	}))
	defer ts.Close()
	_, err = (online.Client{URL: ts.URL}).Renew(ctx, "L-1")
	if !errors.Is(err, online.ErrOffline) || !errors.Is(err, context.Canceled) {
		t.Errorf("cancelled during the answer: %v", err)
	}
}

func TestRegistryEditsAreNotLost(t *testing.T) {
	r := Registry{filepath.Join(t.TempDir(), "customers.json")}
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Go(func() {
			if err := r.Edit(func(l *Customers) error {
				*l = append(*l, &Customer{Code: NewCode(), LicenseID: fmt.Sprint(i)})
				return nil
			}); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	l, err := r.Load()
	if err != nil || len(l) != 20 {
		t.Fatalf("%d customers, %v", len(l), err)
	}
	boom := errors.New("boom")
	if err := r.Edit(func(l *Customers) error { *l = nil; return boom }); err != boom {
		t.Fatal(err)
	}
	if l, _ := r.Load(); len(l) != 20 {
		t.Fatal("a failed edit was saved")
	}
	if err := r.Edit(func(l *Customers) error { *l = append(*l, nil); return nil }); err == nil {
		t.Error("saved a null customer, which Load refuses")
	}
	if left, _ := filepath.Glob(filepath.Join(filepath.Dir(r.Path), ".customers-*")); len(left) != 0 {
		t.Errorf("left behind: %v", left)
	}
}
