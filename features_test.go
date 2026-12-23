package licensing

import (
	"errors"
	"testing"
)

func TestFeatures(t *testing.T) {
	priv, pub := key(1)
	p := sample()
	p.Features = []string{"sales", "payroll"}
	data, err := app.Sign(priv, p)
	if err != nil {
		t.Fatal(err)
	}
	got, err := app.Verify(data, pub)
	if err != nil || !got.HasFeature("payroll") || got.HasFeature("stock") {
		t.Fatalf("%+v %v", got, err)
	}
	all := sample()
	for _, c := range []struct {
		name string
		st   Status
		want bool
	}{
		{"disabled", Status{State: StateDisabled}, true},
		{"trial", Status{State: StateTrial, License: got}, true}, // the licence is not in effect
		{"licensed", Status{State: StateLicensed, License: got}, false},
		{"expired", Status{State: StateExpired, License: got}, false},
		{"licence without a list", Status{State: StateLicensed, License: &all}, true},
	} {
		if c.st.HasFeature("stock") != c.want {
			t.Errorf("%s: %v", c.name, !c.want)
		}
	}
	p.Features = []string{" sales"}
	if _, err := app.Sign(priv, p); !errors.Is(err, ErrMalformed) {
		t.Errorf("feature with spaces: %v", err)
	}
}
