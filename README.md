# go-licensing

Go building blocks for selling an application per customer, offline: signed licence files, machine binding, a trial, and the rules that decide what a customer may still do.

The application stores the licence text and the trial record, and enforces the result. The module keeps no state, serves no HTTP, reads no settings and logs nothing. It uses only the standard library, without cgo.

```
go get github.com/i-ebraheem/go-licensing
```

| Package | Contents |
|---|---|
| `go-licensing` (`licensing`) | `Config`, `Product`: sign, verify, fingerprint, trial, `Evaluate` |
| `go-licensing/seller` | For the seller's own tool: key files, licence IDs, plans, `Check`. Never ship it to customers. |

## Use

```go
var product = licensing.New(licensing.Config{
	Name: "myapp", Format: "myapp-license-1", SignContext: "myapp license v1\n",
	FingerprintSalt: "myapp/machine/v1:", TrialSalt: "myapp/trial/v1:some-random-text",
	TrialDays: 14, ReadOnlyDays: 14,
})
```

See [example_test.go](example_test.go) for signing and evaluating a licence.

**Never change `Name`, `Format`, `SignContext` or the salts once you have customers.** Every licence, fingerprint or trial record made with the old values would stop being valid. Pin them with a test on a stored licence file.

Keep the public key in a variable of your own package, so that builds can set it with `-ldflags "-X yourapp/license.PublicKey=..."`, and decode it with `licensing.DecodeKeys`. Pass `Input.Enabled` false when it is empty (development builds).

## States

| State | When | Read-only |
|---|---|---|
| `disabled` | `Input.Enabled` is false | no |
| `licensed` | A licence is in effect | no |
| `trial` | No licence in effect, within `TrialDays` | no |
| `trial_expired` | The trial is over, or its record was edited | yes |
| `expired` | Past the licence's `expires_at` | yes |
| `support_expired` | This build is newer than the licence's `support_until` | yes |

- `ReadOnlyDays` after a trial or subscription ends, `ExportOnly` is set too. With 0 there is no such stage.
- A licence for another machine is ignored and the trial applies. A licence without fingerprints works on every machine, unless `RequireMachine` is set.
- Pass the latest time the application has seen as `Input.LastSeen`. Turning the clock back then gains nothing, and more than 24 hours back makes the status read-only.

## Limits

The signature stops forged and edited licences. The trial record and the clock check are light: someone who can edit the program or its database can get around them.
