package seller

import (
	"bytes"
	"crypto/ed25519"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"testing"
	"time"

	"github.com/i-ebraheem/go-licensing"
)

func TestKeyFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "k.key")
	priv, err := CreateKey(path)
	if err != nil {
		t.Fatal(err)
	}
	if st, err := os.Stat(path); err != nil || runtime.GOOS != "windows" && st.Mode().Perm() != 0o600 {
		t.Fatalf("mode %v %v", st.Mode(), err)
	}
	got, err := ReadKey(path)
	if err != nil || !got.Equal(priv) {
		t.Fatalf("ReadKey: %v", err)
	}
	if pub, err := licensing.DecodePublicKey(PublicKey(priv)); err != nil || !pub.Equal(priv.Public()) {
		t.Fatalf("PublicKey: %v", err)
	}
	before, _ := os.ReadFile(path)
	if _, err := CreateKey(path); !errors.Is(err, os.ErrExist) {
		t.Fatalf("second CreateKey: %v", err)
	}
	if after, _ := os.ReadFile(path); !bytes.Equal(before, after) {
		t.Fatal("CreateKey overwrote the key")
	}
	os.WriteFile(path, []byte("junk"), 0o600)
	if _, err := ReadKey(path); err == nil {
		t.Fatal("junk key accepted")
	}
}

func TestDeriveKey(t *testing.T) {
	a := ed25519.NewKeyFromSeed(bytes.Repeat([]byte{1}, 32))
	b := ed25519.NewKeyFromSeed(bytes.Repeat([]byte{2}, 32))
	k := DeriveKey(a, "x")
	if len(k) != 64 || k != DeriveKey(a, "x") || k == DeriveKey(b, "x") || k == DeriveKey(a, "y") {
		t.Fatalf("DeriveKey = %q", k)
	}
}

func TestNewID(t *testing.T) {
	if id := NewID("AB"); !regexp.MustCompile(`^AB-\d{8}-[0-9A-F]{6}$`).MatchString(id) {
		t.Fatal(id)
	}
}

func TestFingerprints(t *testing.T) {
	var l Fingerprints
	l.Set("aaaaa-bbbbb-ccccc-ddddd, ,EEEEE-FFFFF-GGGGG-HHHHH")
	l.Set("11111-22222-33333-44444")
	if len(l) != 3 || l.Check() != nil {
		t.Fatalf("%v %v", l, l.Check())
	}
	if append(l, "ABC").Check() == nil {
		t.Fatal("short fingerprint accepted")
	}
	var f Features
	f.Set("sales, payroll")
	f.Set("stock")
	if f.String() != "sales,payroll,stock" {
		t.Fatalf("features %q", f)
	}
}

func TestForPlan(t *testing.T) {
	base := licensing.Payload{ID: "L", Company: "C", ExpiresAt: "2020-01-01"}
	for plan, expires := range map[string]string{"monthly": "2027-01-31", "annual": "2027-01-31", "lifetime": ""} {
		p, err := ForPlan(base, plan, "2027-01-31")
		if err != nil || p.Plan != plan || p.ExpiresAt != expires || p.SupportUntil != "2027-01-31" || p.IssuedAt.IsZero() || p.ID != "L" {
			t.Errorf("%s: %+v %v", plan, p, err)
		}
	}
	for _, bad := range [][3]string{{"", "annual", "2027-01-31"}, {"C", "weekly", "2027-01-31"}, {"C", "annual", ""}, {"C", "annual", "soon"}} {
		if _, err := ForPlan(licensing.Payload{Company: bad[0]}, bad[1], bad[2]); err == nil {
			t.Errorf("%v accepted", bad)
		}
	}
}

func TestCheck(t *testing.T) {
	pr := licensing.New(licensing.Config{Name: "app", Format: "f", SignContext: "c", FingerprintSalt: "s", TrialSalt: "t", RequireMachine: true})
	const fp = "AAAAA-BBBBB-CCCCC-DDDDD"
	p := &licensing.Payload{Fingerprints: []string{fp}, SupportUntil: "2026-06-30"}
	now := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, f := range []string{"", fp} {
		if st, err := Check(pr, p, f, "2026-01-01", now); err != nil || st.State != licensing.StateLicensed {
			t.Errorf("fingerprint %q: %v %v", f, st.State, err)
		}
	}
	if _, err := Check(pr, p, "ZZZZZ-ZZZZZ-ZZZZZ-ZZZZZ", "", now); err != licensing.ErrWrongMachine {
		t.Errorf("other machine: %v", err)
	}
	if st, err := Check(pr, p, "", "2026-07-01", now); err == nil || st.State != licensing.StateSupportExpired {
		t.Errorf("newer build: %v %v", st.State, err)
	}
	p.Fingerprints = []string{"", fp}
	if _, err := Check(pr, p, "", "", now); err != nil {
		t.Errorf("blank entry before a good one: %v", err)
	}
	p.Fingerprints = nil
	if _, err := Check(pr, p, "", "", now); err != licensing.ErrWrongMachine {
		t.Errorf("no machine, but the product requires one: %v", err)
	}
}
