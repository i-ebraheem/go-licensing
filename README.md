# go-licensing

Go building blocks for selling an application per customer, offline: signed licence files, machine binding, a trial, and the rules that decide what a customer may still do.

The application stores one small record and enforces the result. The module opens no database, reads no settings and logs nothing by itself. It uses only the standard library, without cgo.

```
go get github.com/i-ebraheem/go-licensing
```

| Package | Contents |
|---|---|
| `go-licensing` (`licensing`) | `Config` and `Product`: the rules. `Manager`: the rules over your database |
| `go-licensing/online` | Optional: the application's side of online activation |
| `go-licensing/server` | Optional: the seller's licence server and customer list. Never ship it to customers. |
| `go-licensing/seller` | For the seller's own tool: key files, licence IDs, plans, `Check`. Never ship it to customers. |

## Use

```go
var product = licensing.New(licensing.Config{
	Name: "myapp", Format: "myapp-license-1", SignContext: "myapp license v1\n",
	FingerprintSalt: "myapp/machine/v1:", TrialSalt: "myapp/trial/v1:some-random-text",
	TrialDays: 14, ReadOnlyDays: 14,
})
```

Then implement `licensing.Store` (`Load`, `Update`) over a table of your own, and make a `Manager`:

```go
manager, err := licensing.NewManager(licensing.Options{
	Product: product, Store: store, BuildDate: BuildDate,
	Keys: []string{PublicKey, BackupPublicKey},
})
```

| Call | When |
|---|---|
| `EnsureTrial` | At every start. Records the trial once |
| `Touch` | At start and every hour. Moves the clock mark |
| `Status` | On every request. Refuse changes when `ReadOnly`, everything but export and activation when `ExportOnly` |
| `Activate` | When the customer gives a licence file |

[example_test.go](example_test.go) shows signing and evaluating a licence without a `Manager`.

**Never change `Name`, `Format`, `SignContext` or the salts once you have customers.** Every licence, fingerprint or trial record made with the old values would stop being valid. Pin them with a test on a stored licence file.

Keep the public key in a variable of your own package, so that builds can set it with `-ldflags "-X yourapp/license.PublicKey=..."`, and pass it in `Options.Keys`. When it is empty (development builds) licensing is off. A malformed key is an error: do not start then. So is a `BuildDate` that is not empty or `YYYY-MM-DD`, so check it in your build script.

## States

| State | When | Read-only |
|---|---|---|
| `disabled` | `Input.Enabled` is false | no |
| `licensed` | A licence is in effect | no |
| `trial` | No licence in effect, within `TrialDays` | no |
| `trial_expired` | The trial is over, or its record was edited or starts in the future | yes |
| `expired` | Past the licence's `expires_at` | yes |
| `support_expired` | This build is newer than the licence's `support_until` | yes |

- `ReadOnlyDays` after a trial or subscription ends, `ExportOnly` is set too. With 0 there is no such stage.
- A licence for another machine is ignored and the trial applies. A licence without fingerprints works on every machine, unless `RequireMachine` is set.
- Turning the clock back gains nothing, and more than 24 hours back makes the status read-only until the clock is right.
- A clock once set far ahead can leave the application expired. Any newer licence corrects it. `Activate` refuses a licence older than the stored one.

## Features

`Payload.Features` lists what was sold; ask `Status.HasFeature("payroll")`. A trial includes everything, and so does a licence without a list. Give every licence at least one feature if you sell them separately. A build made before you used features ignores the list.

## Several keys

A licence may be signed with any of `Options.Keys`. Make a backup key with `seller.CreateKey`, keep it away from the main one, and link its public key into every build. If the main key is lost, sign with the backup. If it leaks, also drop its public key from the next build and put the backup first in `Options.Keys` (a blank first key turns licensing off); licences the old key signed stop working there and need replacing. A secret made with `seller.DeriveKey` belongs to one key, so keep a copy of it too.

## Online activation

The seller runs `server.Server` over a JSON customer list, with HTTPS in front and a key of its own (add its public key to `Options.Keys`). A proxy on the same machine or private network has to add the client's address to `X-Forwarded-For`, or all customers share one limit on failed tries. A customer gets an activation code. The application calls `online.Client.Activate` with it, later `Renew` about once a day, and passes the text to `Manager.Activate`. Payments, new dates and machine changes are edits of the list (`server.Registry.Edit`). When the server cannot be reached, the current licence stays in effect.

## Limits

The signature stops forged and edited licences. The trial record and the clock check are light: someone who can edit the program or its database can get around them.
