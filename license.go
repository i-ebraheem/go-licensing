package licensing

import (
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// maxFileSize caps what Parse reads: a real licence file is about 1 KiB.
const maxFileSize = 64 << 10

// Payload is the signed content of a licence. Plan, Edition and Clients are for
// the application: no rule here reads them.
type Payload struct {
	Product      string    `json:"product"`
	ID           string    `json:"id"`
	Customer     string    `json:"customer"`
	Company      string    `json:"company"`
	Plan         string    `json:"plan,omitempty"` // such as monthly, annual or lifetime
	Edition      string    `json:"edition,omitempty"`
	IssuedAt     time.Time `json:"issued_at"`
	SupportUntil string    `json:"support_until"`          // YYYY-MM-DD, inclusive
	ExpiresAt    string    `json:"expires_at,omitempty"`   // YYYY-MM-DD, inclusive; empty = perpetual
	Fingerprints []string  `json:"fingerprints,omitempty"` // empty = not bound to a machine
	Clients      int       `json:"clients,omitempty"`      // client PCs the licence allows
	Notes        string    `json:"notes,omitempty"`
	Features     []string  `json:"features,omitempty"` // what was sold; empty = everything
}

// File is the on-disk licence: base64 payload JSON plus a base64 Ed25519
// signature over Config.SignContext and the payload bytes.
type File struct {
	Format    string `json:"format"`
	Payload   string `json:"payload"`
	Signature string `json:"signature"`
}

// Errors of licence files and keys. ErrMalformed may be wrapped with details.
var (
	ErrMalformed    = errors.New("license file is malformed")
	ErrSignature    = errors.New("license signature is invalid")
	ErrProduct      = errors.New("license is for another product")
	ErrWrongMachine = errors.New("license is bound to another machine")
	ErrNoKey        = errors.New("no license public key in this build")
)

// DecodePublicKey decodes a base64 Ed25519 public key.
func DecodePublicKey(s string) (ed25519.PublicKey, error) {
	b, err := base64.StdEncoding.DecodeString(strings.TrimSpace(s))
	if err != nil || len(b) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("invalid public key: want base64 of %d bytes", ed25519.PublicKeySize)
	}
	return ed25519.PublicKey(b), nil
}

// DecodeKeys decodes the public keys linked into a build. A blank main key is
// ErrNoKey (licensing is off); other blank keys are left out.
func DecodeKeys(main string, others ...string) ([]ed25519.PublicKey, error) {
	if strings.TrimSpace(main) == "" {
		return nil, ErrNoKey
	}
	var keys []ed25519.PublicKey
	for i, s := range append([]string{main}, others...) {
		if strings.TrimSpace(s) == "" {
			continue
		}
		k, err := DecodePublicKey(s)
		if err != nil {
			return nil, fmt.Errorf("key %d: %w", i+1, err)
		}
		keys = append(keys, k)
	}
	return keys, nil
}

// Perpetual reports whether the licence has no expiry date.
func (p *Payload) Perpetual() bool { return p.ExpiresAt == "" }

// Bound reports whether the licence is bound to machine fingerprints.
func (p *Payload) Bound() bool { return len(p.Fingerprints) > 0 }

// MatchesMachine reports whether fp is allowed by the licence. Unbound
// licences match every machine; with Config.RequireMachine, Verify never
// returns one and Evaluate never accepts one.
func (p *Payload) MatchesMachine(fp string) bool {
	if !p.Bound() {
		return true
	}
	n := NormalizeFingerprint(fp)
	if n == "" {
		return false
	}
	for _, f := range p.Fingerprints {
		if NormalizeFingerprint(f) == n {
			return true
		}
	}
	return false
}

// HasFeature reports whether the licence includes a feature. A licence without
// a list includes everything, so licences sold before features existed keep all
// of them.
func (p *Payload) HasFeature(name string) bool {
	return len(p.Features) == 0 || slices.Contains(p.Features, name)
}

// Validate checks the payload fields a licence of this product needs.
func (pr *Product) Validate(p *Payload) error {
	if p.Product != pr.cfg.Name {
		return ErrProduct
	}
	if strings.TrimSpace(p.ID) == "" || strings.TrimSpace(p.Company) == "" {
		return fmt.Errorf("%w: id and company are required", ErrMalformed)
	}
	if _, err := time.Parse(DateLayout, p.SupportUntil); err != nil {
		return fmt.Errorf("%w: support_until must be YYYY-MM-DD", ErrMalformed)
	}
	if p.ExpiresAt != "" {
		if _, err := time.Parse(DateLayout, p.ExpiresAt); err != nil {
			return fmt.Errorf("%w: expires_at must be YYYY-MM-DD", ErrMalformed)
		}
	}
	for _, f := range p.Features {
		if f == "" || f != strings.TrimSpace(f) {
			return fmt.Errorf("%w: feature %q is blank or has spaces around it", ErrMalformed, f)
		}
	}
	if pr.cfg.RequireMachine {
		if !p.Bound() {
			return fmt.Errorf("%w: at least one fingerprint is required", ErrMalformed)
		}
		for _, f := range p.Fingerprints {
			if !ValidFingerprint(f) {
				return fmt.Errorf("%w: fingerprint %q is not XXXXX-XXXXX-XXXXX-XXXXX", ErrMalformed, f)
			}
		}
	}
	return nil
}

func (pr *Product) signedBytes(body []byte) []byte {
	return append([]byte(pr.cfg.SignContext), body...)
}

// Sign builds a licence file for p with the seller's private key. An empty
// p.Product is filled in, and fingerprints are stored in canonical form.
func (pr *Product) Sign(priv ed25519.PrivateKey, p Payload) ([]byte, error) {
	if len(priv) != ed25519.PrivateKeySize {
		return nil, errors.New("licensing: Sign needs an Ed25519 private key")
	}
	if p.Product == "" {
		p.Product = pr.cfg.Name
	}
	p.Fingerprints = append([]string(nil), p.Fingerprints...)
	for i, f := range p.Fingerprints {
		p.Fingerprints[i] = FormatFingerprint(NormalizeFingerprint(f))
	}
	if err := pr.Validate(&p); err != nil {
		return nil, err
	}
	body, err := json.Marshal(p)
	if err != nil {
		return nil, err
	}
	sig := ed25519.Sign(priv, pr.signedBytes(body))
	f := File{Format: pr.cfg.Format, Payload: base64.StdEncoding.EncodeToString(body), Signature: base64.StdEncoding.EncodeToString(sig)}
	out, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(out, '\n'), nil
}

// Parse decodes a licence file without checking the signature, to show what a
// file claims. Never grant anything on its result.
func (pr *Product) Parse(data []byte) (*File, *Payload, error) {
	f, _, p, err := pr.parse(data)
	return f, p, err
}

func (pr *Product) parse(data []byte) (*File, []byte, *Payload, error) {
	if len(data) > maxFileSize {
		return nil, nil, nil, ErrMalformed
	}
	// Some Windows editors save a mark (BOM) in front of the text.
	data = bytes.TrimPrefix(bytes.TrimSpace(data), []byte("\ufeff"))
	var f File
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, nil, nil, ErrMalformed
	}
	if f.Format != pr.cfg.Format || f.Payload == "" || f.Signature == "" {
		return nil, nil, nil, ErrMalformed
	}
	body, err := base64.StdEncoding.DecodeString(f.Payload)
	if err != nil {
		return nil, nil, nil, ErrMalformed
	}
	var p Payload
	if err := json.Unmarshal(body, &p); err != nil {
		return nil, nil, nil, ErrMalformed
	}
	return &f, body, &p, nil
}

// Verify parses data and checks its fields and that one of keys signed it. It
// does not check dates or the machine; Evaluate does.
func (pr *Product) Verify(data []byte, keys ...ed25519.PublicKey) (*Payload, error) {
	f, body, p, err := pr.parse(data)
	if err != nil {
		return nil, err
	}
	sig, err := base64.StdEncoding.DecodeString(f.Signature)
	if err != nil || len(sig) != ed25519.SignatureSize {
		return nil, ErrSignature
	}
	signed := pr.signedBytes(body)
	for _, k := range keys {
		if len(k) == ed25519.PublicKeySize && ed25519.Verify(k, signed, sig) {
			if err := pr.Validate(p); err != nil {
				return nil, err
			}
			return p, nil
		}
	}
	return nil, ErrSignature
}
