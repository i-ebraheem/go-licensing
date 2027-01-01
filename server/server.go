// Package server is the seller's licence server for online activation: a
// customer activates with a code, which registers the machine, and later renews
// by licence ID. Every answer is an ordinary signed licence file. Package online
// is the application's side. Applications shipped to customers must not import
// this package.
package server

import (
	"crypto/ed25519"
	"encoding/json"
	"io"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/i-ebraheem/go-licensing"
	"github.com/i-ebraheem/go-licensing/seller"
)

// Reason says why the server refused a request.
type Reason string

const (
	BadRequest     Reason = "bad_request"     // 400: unreadable, or no valid fingerprint
	UnknownCode    Reason = "unknown_code"    // 404
	UnknownLicense Reason = "unknown_license" // 404
	Disabled       Reason = "disabled"        // 403: Customer.Disabled
	NotRegistered  Reason = "not_registered"  // 403: renewal from a machine that never activated
	Machines       Reason = "machines"        // 409: Customer.Machines are in use
	TooMany        Reason = "too_many"        // 429: too many failures from this address
	Internal       Reason = "internal"        // 500: see the log
)

var statuses = map[Reason]int{BadRequest: 400, UnknownCode: 404, UnknownLicense: 404, Disabled: 403,
	NotRegistered: 403, Machines: 409, TooMany: 429, Internal: 500}

var english = map[Reason]string{
	BadRequest:     "invalid request",
	UnknownCode:    "unknown activation code",
	UnknownLicense: "unknown licence",
	Disabled:       "this licence is suspended: contact your supplier",
	NotRegistered:  "this computer is not registered for this licence: activate it with your code",
	Machines:       "this code is already used on the allowed number of computers: contact your supplier",
	TooMany:        "too many failed attempts: try again in ten minutes",
	Internal:       "the licence server has a problem: try again later",
}

// Failures (unknown code or licence) allowed per client address in failWindow.
// Codes are 80 random bits, so this limits load and noise, not guessing.
const (
	maxFails   = 10
	failWindow = 10 * time.Minute
	maxAddrs   = 10000 // addresses counted at once
)

// Server answers activations and renewals. Set the fields before Handler.
type Server struct {
	Product  *licensing.Product
	Key      ed25519.PrivateKey // use a key of its own, not the seller's main key
	Registry Registry
	// Message is the text shown to the customer; nil or "" is English.
	Message func(Reason) string
	// Logf gets one line per licence given and per internal error; nil: none.
	Logf func(format string, args ...any)
	// Now replaces the clock of the failure limit and Customer.LastSeen.
	Now func() time.Time

	mu    sync.Mutex
	fails map[string]*failCount
}

type failCount struct {
	n     int
	since time.Time
}

// Handler serves GET /v1/health, POST /v1/activate and POST /v1/renew. It
// speaks plain HTTP: put HTTPS in front. Behind a proxy on the same machine or
// private network, the client's address is the last X-Forwarded-For entry.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /v1/activate", func(w http.ResponseWriter, r *http.Request) { s.answer(w, r, true) })
	mux.HandleFunc("POST /v1/renew", func(w http.ResponseWriter, r *http.Request) { s.answer(w, r, false) })
	return mux
}

type request struct {
	Code        string `json:"code"`       // activate
	LicenseID   string `json:"license_id"` // renew
	Fingerprint string `json:"fingerprint"`
	Version     string `json:"version"`
}

// refusal is a Reason as an error.
type refusal Reason

func (r refusal) Error() string { return string(r) }

func (s *Server) answer(w http.ResponseWriter, r *http.Request, activate bool) {
	var in request
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&in); err != nil || !licensing.ValidFingerprint(in.Fingerprint) {
		s.refuse(w, BadRequest)
		return
	}
	fp := licensing.FormatFingerprint(licensing.NormalizeFingerprint(in.Fingerprint))
	addr := clientAddr(r)
	if s.blocked(addr) {
		s.refuse(w, TooMany)
		return
	}
	var c Customer
	err := s.Registry.Edit(func(l *Customers) error {
		found, unknown := l.ByLicense(in.LicenseID), UnknownLicense
		if activate {
			found, unknown = l.ByCode(in.Code), UnknownCode
		}
		if found == nil {
			return refusal(unknown)
		}
		if err := register(found, fp, activate); err != nil {
			return err
		}
		found.LastSeen = s.now().UTC().Truncate(time.Second)
		c = *found
		return nil
	})
	if why, ok := err.(refusal); ok {
		if Reason(why) == UnknownCode || Reason(why) == UnknownLicense {
			s.failed(addr)
		}
		s.refuse(w, Reason(why))
		return
	}
	if err != nil {
		s.logf("ERROR customer list: %v", err)
		s.refuse(w, Internal)
		return
	}
	// The machine stays registered when signing fails, so the next try works.
	file, err := s.sign(c)
	if err != nil {
		s.logf("ERROR signing %s: %v", c.LicenseID, err)
		s.refuse(w, Internal)
		return
	}
	what := "renewed"
	if activate {
		what = "activated"
	}
	s.logf("%s %s (%s) on %s, %s until %s, app %.40q", what, c.LicenseID, c.Company, fp, c.Plan, c.Until, in.Version)
	writeJSON(w, http.StatusOK, map[string]string{"license": string(file)})
}

// register checks that the machine fp may have c's licence, and adds a new one
// on activation.
func register(c *Customer, fp string, activate bool) error {
	n := licensing.NormalizeFingerprint(fp)
	same := func(f string) bool { return licensing.NormalizeFingerprint(f) == n } // one typed by hand too
	switch {
	case c.Disabled:
		return refusal(Disabled)
	case slices.ContainsFunc(c.Fingerprints, same):
		return nil
	case !activate:
		return refusal(NotRegistered)
	case len(c.Fingerprints) >= c.Machines:
		return refusal(Machines)
	}
	c.Fingerprints = append(c.Fingerprints, fp)
	return nil
}

func (s *Server) sign(c Customer) ([]byte, error) {
	p, err := seller.ForPlan(licensing.Payload{ID: c.LicenseID, Customer: c.Customer, Company: c.Company,
		Fingerprints: c.Fingerprints, Clients: c.Clients, Features: c.Features}, c.Plan, c.Until)
	if err != nil {
		return nil, err
	}
	return s.Product.Sign(s.Key, p)
}

func (s *Server) refuse(w http.ResponseWriter, why Reason) {
	text := ""
	if s.Message != nil {
		text = s.Message(why)
	}
	if text == "" {
		text = english[why]
	}
	writeJSON(w, statuses[why], map[string]string{"error": text, "code": string(why)})
}

func (s *Server) logf(format string, args ...any) {
	if s.Logf != nil {
		s.Logf(format, args...)
	}
}

func (s *Server) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// blocked reports whether addr has used up its failures.
func (s *Server) blocked(addr string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	c := s.fails[addr]
	return c != nil && s.now().Sub(c.since) < failWindow && c.n >= maxFails
}

// failed counts a failure of addr. When there are too many addresses it starts
// again from nothing: cheaper than looking for old ones, and it costs a guesser
// more addresses than it gives back in tries.
func (s *Server) failed(addr string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	c := s.fails[addr]
	if c == nil || now.Sub(c.since) >= failWindow {
		if s.fails == nil || c == nil && len(s.fails) >= maxAddrs {
			s.fails = map[string]*failCount{}
		}
		c = &failCount{since: now}
		s.fails[addr] = c
	}
	c.n++
}

// shared is the range of addresses that VPNs such as Tailscale use.
var shared = netip.MustParsePrefix("100.64.0.0/10")

// clientAddr is the address whose failures count together. A connection from
// this machine or a private network comes from a proxy, which adds the client to
// the end of X-Forwarded-For; from anywhere else that header proves nothing.
func clientAddr(r *http.Request) string {
	peer, ok := parseAddr(r.RemoteAddr)
	if !ok || peer.IsLoopback() || peer.IsPrivate() || peer.IsLinkLocalUnicast() || shared.Contains(peer) { // !ok: a Unix socket
		all := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
		if last, ok := parseAddr(strings.TrimSpace(all[len(all)-1])); ok {
			peer = last
		}
	}
	if peer.Is6() { // one customer has a whole /64
		p, _ := peer.Prefix(64)
		return p.String()
	}
	return peer.String()
}

// parseAddr reads an IP address with or without a port.
func parseAddr(s string) (netip.Addr, bool) {
	a, err := netip.ParseAddr(s)
	if err != nil {
		ap, err := netip.ParseAddrPort(s)
		if err != nil {
			return a, false
		}
		a = ap.Addr()
	}
	return a.Unmap().WithZone(""), true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
