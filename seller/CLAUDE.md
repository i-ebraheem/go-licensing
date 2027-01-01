# seller

## Overview
What a seller's licence tool needs besides `licensing.Product.Sign`: signing key files, licence IDs, plans, flag types and checks. The [server](../server/CLAUDE.md) package uses it too.

## Interface
- `CreateKey(path)`, `ReadKey(path)`: write and read a signing key file (the base64 Ed25519 seed on one line). `[seller.go:CreateKey]` `[seller.go:ReadKey]`
- `PublicKey(priv) string`: the base64 public key that builds link in. `[seller.go:PublicKey]`
- `DeriveKey(priv, label) string`: another secret derived from the signing key, in hex. `[seller.go:DeriveKey]`
- `NewID(prefix) string`: a licence ID, `PREFIX-YYYYMMDD-XXXXXX`. `[seller.go:NewID]`
- `Fingerprints`, `Features`: `flag.Value` types that can be repeated or hold comma-separated values. `[seller.go:Fingerprints]` `[seller.go:Features]`
- `Fingerprints.Check() error`: reports the first entry that is not a fingerprint. `[seller.go:Fingerprints.Check]`
- `CheckDate(name, v, required) error`: checks the date value of a flag. `[seller.go:CheckDate]`
- `ForPlan(payload, plan, until) (licensing.Payload, error)`: fills in the plan's dates. `[seller.go:ForPlan]`
- `Check(product, payload, fingerprint, buildDate, now) (licensing.Status, error)`: evaluates a licence that is already verified. `[seller.go:Check]`

## Invariants
- Applications shipped to customers must not import this package. `[seller.go:package seller]`
- `CreateKey` never overwrites a file (`O_EXCL`), and removes its own file when writing fails. `[seller.go:CreateKey]`
- Use a different `DeriveKey` label per product and purpose, and never change one in use. `[seller.go:DeriveKey]`
- `monthly` and `annual` licences expire after `until`, their last valid day; a `lifetime` licence never expires, but covers only builds released until that date. Any other plan, a blank company, or a missing or invalid date is an error. `[seller.go:ForPlan]`
- `ForPlan` replaces `Plan`, `SupportUntil`, `ExpiresAt` and `IssuedAt`. `[seller.go:ForPlan]`
- `Fingerprints.Set` accepts invalid entries; call `Check` as well. `[seller.go:Fingerprints.Set]` `[seller.go:Fingerprints.Check]`
- `Check` does not verify a signature. An empty fingerprint stands for one of the licence's own machines, and an empty build date skips the support check. `[seller.go:Check]`
- `Check` returns an error whenever the licence is not in effect: with the `Status` set if it is read-only, and with an empty `Status` if the machine is wrong or the licence fits no machine. `[seller.go:Check]`

## Side Effects
- `CreateKey` creates a private key file with mode 0600; `ReadKey` reads one. `[seller.go:CreateKey]` `[seller.go:ReadKey]`
- `CreateKey` and `NewID` use the system's random source. `[seller.go:CreateKey]` `[seller.go:NewID]`
- `NewID` and `ForPlan` read the system clock. `[seller.go:NewID]` `[seller.go:ForPlan]`

## Verification
- Run: `go test ./...` from the repository root.
