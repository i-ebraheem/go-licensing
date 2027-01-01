package licensing

import (
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

func config(name string) Config {
	return Config{Name: name, Format: name + "-license-1", SignContext: name + " license v1\n",
		FingerprintSalt: name + "/machine:", TrialSalt: name + "/trial:", TrialDays: 14, ReadOnlyDays: 14}
}

func strict(c Config) *Product { c.RequireMachine = true; return New(c) }

var (
	app   = New(config("app"))
	bound = strict(config("app")) // the same product, but every licence needs a machine
	appFP = app.HashMachineID("machine-a")
)

func key(b byte) (ed25519.PrivateKey, ed25519.PublicKey) {
	k := ed25519.NewKeyFromSeed(bytes.Repeat([]byte{b}, ed25519.SeedSize))
	return k, k.Public().(ed25519.PublicKey)
}

func sample() Payload {
	return Payload{ID: "L-1", Customer: "Ahmed", Company: "Example Co",
		IssuedAt: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), SupportUntil: "2027-01-01"}
}

func day(s string) time.Time {
	t, err := time.Parse(DateLayout, s)
	if err != nil {
		panic(err)
	}
	return t.Add(12 * time.Hour)
}

// rawFile signs p with any format and context, without Sign's checks.
func rawFile(priv ed25519.PrivateKey, format, context string, p Payload) []byte {
	body, _ := json.Marshal(p)
	sig := ed25519.Sign(priv, append([]byte(context), body...))
	out, _ := json.Marshal(File{format, base64.StdEncoding.EncodeToString(body), base64.StdEncoding.EncodeToString(sig)})
	return out
}

func TestNewPanicsOnIncompleteConfig(t *testing.T) {
	for name, edit := range map[string]func(*Config){
		"Name":            func(c *Config) { c.Name = "" },
		"Format":          func(c *Config) { c.Format = "" },
		"SignContext":     func(c *Config) { c.SignContext = "" },
		"FingerprintSalt": func(c *Config) { c.FingerprintSalt = "" },
		"TrialSalt":       func(c *Config) { c.TrialSalt = "" },
		"period":          func(c *Config) { c.TrialDays = -1 },
	} {
		func() {
			defer func() {
				if r := recover(); r == nil || !strings.Contains(fmt.Sprint(r), name) {
					t.Errorf("%s: recovered %v", name, r)
				}
			}()
			c := config("app")
			edit(&c)
			New(c)
		}()
	}
}

func TestSignVerify(t *testing.T) {
	priv, pub := key(1)
	_, other := key(2)
	data, err := app.Sign(priv, sample())
	if err != nil {
		t.Fatal(err)
	}
	p, err := app.Verify(data, pub)
	if err != nil || p.Company != "Example Co" || p.Product != "app" {
		t.Fatalf("good licence: %+v %v", p, err)
	}
	if _, err := app.Verify(data, other, pub); err != nil {
		t.Fatalf("second key: %v", err)
	}
	for name, keys := range map[string][]ed25519.PublicKey{"other": {other}, "none": nil, "short": {pub[:5]}} {
		if _, err := app.Verify(data, keys...); err != ErrSignature {
			t.Errorf("%s key: %v", name, err)
		}
	}

	for _, text := range []string{"\ufeff" + string(data), " \r\n" + string(data) + "\n"} {
		if _, err := app.Verify([]byte(text), pub); err != nil {
			t.Errorf("saved again by an editor: %v", err)
		}
	}

	var f File
	if err := json.Unmarshal(data, &f); err != nil {
		t.Fatal(err)
	}
	body, _ := base64.StdEncoding.DecodeString(f.Payload)
	f.Payload = base64.StdEncoding.EncodeToString(bytes.Replace(body, []byte("Example Co"), []byte("Another Co"), 1))
	tampered, _ := json.Marshal(f)
	if _, err := app.Verify(tampered, pub); err != ErrSignature {
		t.Fatalf("tampered: %v", err)
	}
	for _, junk := range [][]byte{nil, []byte("hello"), []byte("{}"), make([]byte, maxFileSize+1)} {
		if _, err := app.Verify(junk, pub); err != ErrMalformed {
			t.Fatalf("junk of %d bytes: %v", len(junk), err)
		}
	}
}

// A licence of another product never verifies, even when signed with the same
// key, and neither does a file that borrows only some of this product's values.
func TestOtherProduct(t *testing.T) {
	priv, pub := key(1)
	c, o := config("app"), config("other")
	mine, theirs := sample(), sample()
	mine.Product, theirs.Product = "app", "other"
	if _, err := app.Verify(rawFile(priv, c.Format, c.SignContext, mine), pub); err != nil {
		t.Fatalf("control: %v", err)
	}
	for _, x := range []struct {
		format, context string
		p               Payload
		want            error
	}{
		{o.Format, o.SignContext, theirs, ErrMalformed},
		{o.Format, c.SignContext, mine, ErrMalformed},
		{c.Format, o.SignContext, mine, ErrSignature},
		{c.Format, c.SignContext, theirs, ErrProduct},
	} {
		if _, err := app.Verify(rawFile(priv, x.format, x.context, x.p), pub); err != x.want {
			t.Errorf("%q %q %q: %v, want %v", x.format, x.context, x.p.Product, err, x.want)
		}
	}
}

func TestSignRejectsBadPayload(t *testing.T) {
	priv, _ := key(1)
	for name, edit := range map[string]func(*Payload){
		"support":     func(p *Payload) { p.SupportUntil = "next year" },
		"expiry":      func(p *Payload) { p.ExpiresAt = "soon" },
		"id":          func(p *Payload) { p.ID = " " },
		"company":     func(p *Payload) { p.Company = "" },
		"unbound":     func(p *Payload) {},
		"fingerprint": func(p *Payload) { p.Fingerprints = []string{"ABC"} },
	} {
		p := sample()
		edit(&p)
		if _, err := bound.Sign(priv, p); !errors.Is(err, ErrMalformed) {
			t.Errorf("%s: %v", name, err)
		}
	}
	p := sample()
	p.Product = "other"
	if _, err := app.Sign(priv, p); err != ErrProduct {
		t.Errorf("product: %v", err)
	}
	for _, k := range []ed25519.PrivateKey{nil, priv[:32]} {
		if _, err := app.Sign(k, sample()); err == nil {
			t.Errorf("signed with a key of %d bytes", len(k))
		}
	}
}

func TestSignStoresCanonicalFingerprints(t *testing.T) {
	priv, pub := key(1)
	p := sample()
	in := []string{"abcde fghij klmno pqrst"}
	p.Fingerprints = in
	data, err := app.Sign(priv, p)
	if err != nil {
		t.Fatal(err)
	}
	got, err := app.Verify(data, pub)
	if err != nil || len(got.Fingerprints) != 1 || got.Fingerprints[0] != "ABCDE-FGHIJ-KLMNO-PQRST" {
		t.Fatalf("%+v %v", got, err)
	}
	if in[0] != "abcde fghij klmno pqrst" {
		t.Fatal("Sign changed the caller's slice")
	}
}

func TestRequireMachine(t *testing.T) {
	priv, pub := key(1)
	c := config("app")
	p := sample()
	p.Product = "app"
	unbound := rawFile(priv, c.Format, c.SignContext, p)
	if _, err := app.Verify(unbound, pub); err != nil {
		t.Fatalf("unbound licence, machine optional: %v", err)
	}
	if _, err := bound.Verify(unbound, pub); !errors.Is(err, ErrMalformed) {
		t.Fatalf("unbound licence, machine required: %v", err)
	}
	// Evaluate refuses one too, even if the caller skipped Verify.
	in := Input{Enabled: true, License: &p, Now: day("2026-02-01"), Fingerprint: appFP}
	if st := app.Evaluate(in); st.State != StateLicensed {
		t.Errorf("machine optional: %+v", st)
	}
	if st := bound.Evaluate(in); st.State != StateTrial || st.LicenseError != "machine" {
		t.Errorf("machine required: %+v", st)
	}
}

func TestDecodeKeys(t *testing.T) {
	_, a := key(1)
	_, b := key(2)
	as, bs := base64.StdEncoding.EncodeToString(a), base64.StdEncoding.EncodeToString(b)
	if _, err := DecodeKeys(" ", bs); err != ErrNoKey {
		t.Errorf("blank main key: %v", err)
	}
	if keys, err := DecodeKeys(as, "", bs+"\n"); err != nil || len(keys) != 2 || !keys[0].Equal(a) || !keys[1].Equal(b) {
		t.Errorf("two keys: %v %v", keys, err)
	}
	for _, bad := range [][]string{{"not a key"}, {as, "not a key"}} {
		if _, err := DecodeKeys(bad[0], bad[1:]...); err == nil || err == ErrNoKey {
			t.Errorf("%v: %v", bad, err)
		}
	}
}

func TestFingerprint(t *testing.T) {
	a := app.HashMachineID("0123456789abcdef")
	if a != app.HashMachineID(" 0123456789ABCDEF\n") || len(a) != 23 || strings.Count(a, "-") != 3 || !ValidFingerprint(a) {
		t.Fatalf("fingerprint %q", a)
	}
	if app.HashMachineID("other") == a || New(config("other")).HashMachineID("0123456789abcdef") == a {
		t.Fatal("machines or products share a fingerprint")
	}
	if app.HashMachineID("  ") != "" {
		t.Fatal("blank machine ID has a fingerprint")
	}
	p := sample()
	if !p.MatchesMachine("") || !p.MatchesMachine(a) {
		t.Fatal("unbound licence must match any machine")
	}
	p.Fingerprints = []string{strings.ToLower(strings.ReplaceAll(a, "-", " "))}
	if !p.MatchesMachine(a) || p.MatchesMachine(app.HashMachineID("other")) || p.MatchesMachine("") {
		t.Fatal("bound licence matches the wrong machines")
	}
}

// A failed read is tried again; a good one is kept.
func TestMachineIDIsRemembered(t *testing.T) {
	calls := 0
	id := remember(func() (string, error) {
		if calls++; calls < 3 {
			return "", errors.New("not ready")
		}
		return "PC-1", nil
	})
	for i, want := range []string{"", "", "PC-1", "PC-1"} {
		if got := id(); got != want {
			t.Errorf("call %d: %q, want %q", i+1, got, want)
		}
	}
	if calls != 3 {
		t.Errorf("read %d times, want 3", calls)
	}
}

func TestErrorCode(t *testing.T) {
	for err, want := range map[error]string{nil: "", ErrSignature: "signature", ErrWrongMachine: "machine", ErrProduct: "product",
		ErrMalformed: "malformed", ErrNoKey: "malformed", fmt.Errorf("stored: %w", ErrSignature): "signature"} {
		if got := ErrorCode(err); got != want {
			t.Errorf("ErrorCode(%v) = %q, want %q", err, got, want)
		}
	}
}
