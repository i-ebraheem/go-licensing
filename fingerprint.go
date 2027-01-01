package licensing

import (
	"crypto/sha256"
	"encoding/base32"
	"strings"
	"sync"
)

// fingerprintLen is the number of letters and digits in a fingerprint.
const fingerprintLen = 20

// thisMachine is the raw machine ID, or "" when the OS gives none.
var thisMachine = remember(machineID)

// remember returns a function that calls read until it succeeds once, and then
// keeps that result: a failure at start, before the system is ready, must not
// last until the next restart.
func remember(read func() (string, error)) func() string {
	var mu sync.Mutex
	var id string
	return func() string {
		mu.Lock()
		defer mu.Unlock()
		if id == "" {
			if got, err := read(); err == nil {
				id = got
			}
		}
		return id
	}
}

// Fingerprint returns this machine's fingerprint for the product, such as
// "ABCDE-FGHIJ-KLMNO-PQRST", or "" when the OS exposes no stable machine ID
// (many containers).
func (pr *Product) Fingerprint() string { return pr.HashMachineID(thisMachine()) }

// HashMachineID turns a raw machine ID into the product's fingerprint.
func (pr *Product) HashMachineID(id string) string {
	id = strings.ToLower(strings.TrimSpace(id))
	if id == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(pr.cfg.FingerprintSalt + id))
	enc := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(sum[:])
	return FormatFingerprint(enc[:fingerprintLen])
}

// ValidFingerprint reports whether s has the length of a fingerprint, however
// it is typed.
func ValidFingerprint(s string) bool { return len(NormalizeFingerprint(s)) == fingerprintLen }

// NormalizeFingerprint uppercases and strips separators so user-typed values
// compare equal to the canonical form.
func NormalizeFingerprint(s string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(s) {
		if (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// FormatFingerprint groups a normalized fingerprint in blocks of five.
func FormatFingerprint(n string) string {
	var parts []string
	for len(n) > 5 {
		parts = append(parts, n[:5])
		n = n[5:]
	}
	if n != "" {
		parts = append(parts, n)
	}
	return strings.Join(parts, "-")
}
