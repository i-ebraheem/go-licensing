package licensing_test

import (
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
	"log"
	"time"

	"github.com/i-ebraheem/go-licensing"
)

func Example() {
	product := licensing.New(licensing.Config{
		Name: "myapp", Format: "myapp-license-1", SignContext: "myapp license v1\n",
		FingerprintSalt: "myapp/machine/v1:", TrialSalt: "myapp/trial/v1:some-random-text",
		TrialDays: 14, ReadOnlyDays: 14,
	})

	// The seller signs a licence.
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		log.Fatal(err)
	}
	file, err := product.Sign(priv, licensing.Payload{ID: "MA-1", Company: "Example Co",
		IssuedAt: time.Now(), SupportUntil: "2099-12-31", ExpiresAt: "2099-12-31"})
	if err != nil {
		log.Fatal(err)
	}

	// The application evaluates it, with the trial record it stored on first start.
	trial := product.NewTrial(time.Now())
	in := licensing.Input{Enabled: true, Trial: &trial, Now: time.Now(), Fingerprint: product.Fingerprint()}
	fmt.Println(product.Evaluate(in).State)
	in.License, in.LicenseErr = product.Verify(file, pub)
	fmt.Println(product.Evaluate(in).State)
	// Output:
	// trial
	// licensed
}
