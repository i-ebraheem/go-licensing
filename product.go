// Package licensing implements offline licensing for applications sold per
// customer: Ed25519-signed licence files, a machine fingerprint, a trial record
// and the pure Product.Evaluate function that turns them into a Status.
//
// It stores nothing, serves no HTTP and reads no settings: the application
// keeps the licence text and the trial record, and enforces the Status. Each
// application describes itself once with a Config. The seller's side (keys,
// licence IDs, plans) is in the seller package.
package licensing

import "time"

// DateLayout is the layout of support_until, expires_at and build dates.
const DateLayout = "2006-01-02"

// ClockSlack is how far the clock may be behind the latest time the app has
// seen (Input.LastSeen) before it counts as set back: time zone and daylight
// saving changes, a PC clock corrected by a few hours.
const ClockSlack = 24 * time.Hour

// Config describes one product. Once licences are sold, never change Name,
// Format, SignContext, FingerprintSalt or TrialSalt: existing licence files,
// machine fingerprints and trial records would stop being valid.
type Config struct {
	// Name is the only product value accepted in a payload.
	Name string
	// Format identifies the licence file layout, such as "myapp-license-1".
	Format string
	// SignContext is prepended to the payload bytes before signing, so a
	// signature made for anything else with the same key never verifies as a
	// licence of this product.
	SignContext string
	// FingerprintSalt makes this product's fingerprints differ from the raw
	// machine ID and from those of other products.
	FingerprintSalt string
	// TrialSalt keys the trial record's MAC. It lives in the binary, so this
	// is a light tamper check, not DRM.
	TrialSalt string

	// TrialDays is the length of the trial from first start.
	TrialDays int
	// ReadOnlyDays is how long the app stays read-only after a trial or a
	// subscription ends before it becomes export-only. 0: it stays read-only.
	ReadOnlyDays int
	// RequireMachine makes a licence without fingerprints malformed. When
	// false such a licence works on every machine.
	RequireMachine bool
}

// Product applies the licensing rules of one Config. It is safe for
// concurrent use.
type Product struct{ cfg Config }

// New returns the Product for c. It panics when a name, format, context or salt
// is empty or a period is out of range: those are mistakes in the program.
func New(c Config) *Product {
	for name, v := range map[string]string{"Name": c.Name, "Format": c.Format, "SignContext": c.SignContext,
		"FingerprintSalt": c.FingerprintSalt, "TrialSalt": c.TrialSalt} {
		if v == "" {
			panic("licensing: Config." + name + " is empty")
		}
	}
	if c.TrialDays < 0 || c.ReadOnlyDays < 0 {
		panic("licensing: negative period in Config")
	}
	return &Product{c}
}

// Config returns the configuration of the product.
func (pr *Product) Config() Config { return pr.cfg }
