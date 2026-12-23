package licensing

import (
	"testing"
	"time"
)

// Made by v0.1.0. Customers hold records like these, so every later version
// must accept them and make the same: if this test fails, fix the code, never
// the values.
const v010Licence = `{
  "format": "app-license-1",
  "payload": "eyJwcm9kdWN0IjoiYXBwIiwiaWQiOiJMLTEiLCJjdXN0b21lciI6IkFobWVkIiwiY29tcGFueSI6IkV4YW1wbGUgXHUwMDNjXHUwMDI2XHUwMDNlIENvIiwicGxhbiI6ImFubnVhbCIsImVkaXRpb24iOiJzdGFuZGFyZCIsImlzc3VlZF9hdCI6IjIwMjYtMDEtMDJUMDM6MDQ6MDVaIiwic3VwcG9ydF91bnRpbCI6IjIwMjctMDEtMzEiLCJleHBpcmVzX2F0IjoiMjAyNy0wMS0zMSIsImZpbmdlcnByaW50cyI6WyJBQUFBQS1CQkJCQi1DQ0NDQy1ERERERCJdLCJjbGllbnRzIjoyLCJub3RlcyI6Im4ifQ==",
  "signature": "DGWGCdaKnB79vxIrptXtd9EXgeAGhFSFMZnha9KcDbhbCafjZAB+Z3A/CtkGI6U78rg1/6fO9H5BObE4ff2rCQ=="
}
`

func TestRecordsOfV010(t *testing.T) {
	priv, pub := key(7)
	p, err := app.Verify([]byte(v010Licence), pub)
	if err != nil || p.ID != "L-1" || p.Company != "Example <&> Co" || p.Clients != 2 || !p.HasFeature("anything") {
		t.Fatalf("licence: %+v %v", p, err)
	}
	if again, err := app.Sign(priv, *p); err != nil || string(again) != v010Licence {
		t.Fatalf("signed again: %v\n%s", err, again)
	}
	if fp := app.HashMachineID("0123456789abcdef"); fp != "STJBU-4Z5V3-HHQEK-GJPY7" {
		t.Fatalf("fingerprint = %s", fp)
	}
	if !app.TrialValid(Trial{StartedAt: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC), InstallID: "809fe1fb3343602ee230546b",
		MAC: "a68bb11379bb1e2446196ab73de2a7805dfdc3b93dee136179d570a4d3c8ecb3"}) {
		t.Fatal("trial record")
	}
}

// No input may panic or verify without the key.
func FuzzVerify(f *testing.F) {
	_, pub := key(9)
	f.Add([]byte(v010Licence))
	f.Add([]byte("{}"))
	f.Fuzz(func(t *testing.T, data []byte) {
		if p, err := app.Verify(data, pub); err == nil || p != nil {
			t.Fatalf("verified %q", data)
		}
	})
}
