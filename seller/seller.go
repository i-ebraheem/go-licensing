// Package seller holds what a seller's licence tool needs besides
// licensing.Product.Sign: signing key files, licence IDs, plans and checks.
// Applications shipped to customers must not import it.
package seller

import (
	"crypto/ed25519"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/i-ebraheem/go-licensing"
)

// CreateKey makes a signing key and writes it to path: the base64 Ed25519 seed
// (32 bytes) on one line, mode 0600. It never overwrites a file.
func CreateKey(path string) (ed25519.PrivateKey, error) {
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, os.ErrExist) {
		return nil, fmt.Errorf("%w (refusing to overwrite an existing key)", err)
	}
	if err != nil {
		return nil, err
	}
	_, err = fmt.Fprintln(f, base64.StdEncoding.EncodeToString(priv.Seed()))
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(path) // half a key would only block the next try
		return nil, err
	}
	return priv, nil
}

// ReadKey reads a key file written by CreateKey.
func ReadKey(path string) (ed25519.PrivateKey, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	seed, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(b)))
	if err != nil || len(seed) != ed25519.SeedSize {
		return nil, fmt.Errorf("%s is not a licence signing key", path)
	}
	return ed25519.NewKeyFromSeed(seed), nil
}

// PublicKey returns the base64 public key of priv, as builds link it in.
func PublicKey(priv ed25519.PrivateKey) string {
	return base64.StdEncoding.EncodeToString(priv.Public().(ed25519.PublicKey))
}

// DeriveKey derives another secret from the signing key, in hex: HMAC-SHA256 of
// label under the private seed. The result does not reveal the signing key, and
// the seller backs up one file for both. Use a different label per product and
// purpose, and never change one in use.
func DeriveKey(priv ed25519.PrivateKey, label string) string {
	m := hmac.New(sha256.New, priv.Seed())
	m.Write([]byte(label))
	return hex.EncodeToString(m.Sum(nil))
}

// NewID returns a licence ID: PREFIX-YYYYMMDD-XXXXXX with six random hex digits.
func NewID(prefix string) string {
	b := make([]byte, 3)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%s-%s-%X", prefix, time.Now().UTC().Format("20060102"), b)
}

// Fingerprints is a flag.Value for machine fingerprints: the flag may be
// repeated or hold several separated by commas.
type Fingerprints []string

func (l *Fingerprints) String() string { return strings.Join(*l, ",") }

// Set adds the fingerprints in v.
func (l *Fingerprints) Set(v string) error {
	for _, s := range strings.Split(v, ",") {
		if s = strings.TrimSpace(s); s != "" {
			*l = append(*l, s)
		}
	}
	return nil
}

// Check reports the first entry that is not a fingerprint. Set does not, so
// that a tool can report other mistakes first.
func (l Fingerprints) Check() error {
	for _, f := range l {
		if !licensing.ValidFingerprint(f) {
			return fmt.Errorf("fingerprint %q does not look like XXXXX-XXXXX-XXXXX-XXXXX", f)
		}
	}
	return nil
}

// Features is a flag.Value for Payload.Features: the flag may be repeated or
// hold several separated by commas.
type Features []string

func (l *Features) String() string { return strings.Join(*l, ",") }

// Set adds the features in v.
func (l *Features) Set(v string) error { return (*Fingerprints)(l).Set(v) }

// CheckDate checks the YYYY-MM-DD value of the flag called name.
func CheckDate(name, v string, required bool) error {
	if v == "" {
		if required {
			return fmt.Errorf("-%s is required (YYYY-MM-DD)", name)
		}
		return nil
	}
	if _, err := time.Parse(licensing.DateLayout, v); err != nil {
		return fmt.Errorf("-%s must be YYYY-MM-DD", name)
	}
	return nil
}

// ForPlan completes p, issued now, for a plan. A "monthly" or "annual"
// subscription runs until the paid date and covers builds released until then;
// a "lifetime" licence never ends but covers only builds released until its
// date: the version bought. Errors name the flags -company, -until and -plan.
func ForPlan(p licensing.Payload, plan, until string) (licensing.Payload, error) {
	if strings.TrimSpace(p.Company) == "" {
		return licensing.Payload{}, errors.New("-company is required")
	}
	if err := CheckDate("until", until, true); err != nil {
		return licensing.Payload{}, err
	}
	p.Plan, p.SupportUntil, p.ExpiresAt = plan, until, ""
	p.IssuedAt = time.Now().UTC().Truncate(time.Second)
	switch plan {
	case "monthly", "annual":
		p.ExpiresAt = until
	case "lifetime":
	default:
		return licensing.Payload{}, errors.New("-plan must be monthly, annual or lifetime")
	}
	return p, nil
}

// Check evaluates a verified licence as of now. An empty fingerprint leaves the
// machine unchecked, an empty buildDate the support period. The error says why
// the licence is not in effect; the Status is set unless the machine is wrong.
func Check(pr *licensing.Product, p *licensing.Payload, fingerprint, buildDate string, now time.Time) (licensing.Status, error) {
	if fingerprint != "" && !p.MatchesMachine(fingerprint) {
		return licensing.Status{}, licensing.ErrWrongMachine
	}
	if fingerprint == "" { // pretend to be one of the licence's machines
		if i := slices.IndexFunc(p.Fingerprints, p.MatchesMachine); i >= 0 {
			fingerprint = p.Fingerprints[i]
		}
	}
	st := pr.Evaluate(licensing.Input{Enabled: true, License: p, Now: now, BuildDate: buildDate, Fingerprint: fingerprint})
	if st.LicenseError != "" { // it names no machine, but has to
		return licensing.Status{}, licensing.ErrWrongMachine
	}
	if st.ReadOnly {
		return st, fmt.Errorf("licence is valid but not in effect: %s", st.State)
	}
	return st, nil
}
