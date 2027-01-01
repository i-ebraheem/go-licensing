# go-licensing Blueprint

## System Overview
A Go module for offline licensing of applications sold per customer: signed licence files, machine fingerprints, trials and read-only stages, with optional online activation. It uses only the standard library and no cgo.

The root package `licensing` holds the rules. The application stores the data, enforces the `Status` and describes itself once with a `Config`.

```mermaid
flowchart LR
  subgraph app[Shipped application]
    M[licensing.Manager] --> E[Product.Evaluate]
    O[online.Client]
  end
  M <--> DB[(application's Store)]
  O -- "HTTP POST /v1/activate, /v1/renew" --> S[server.Server]
  O -- "licence text" --> M
  subgraph sellers[Seller only]
    S --> P[seller.ForPlan]
    S --> F[(customers JSON file)]
  end
```

The application passes the text from `online.Client` to `Manager.Activate`; `online` and the root package do not import each other.

## Local Interface & Invariants

### Interface
- `Config`, `New(Config) *Product`, `Product.Config`: describe one product. `[product.go:Config]` `[product.go:New]` `[product.go:Product.Config]`
- `DateLayout`, `ClockSlack`: the date format, and how far the clock may go back (24 hours). `[product.go:DateLayout]` `[product.go:ClockSlack]`
- `Payload`, `File`: the signed content and the licence file. `[license.go:Payload]` `[license.go:File]`
- `Payload.Perpetual`, `Payload.Bound`, `Payload.MatchesMachine`, `Payload.HasFeature`. `[license.go:Payload.Perpetual]` `[license.go:Payload.Bound]` `[license.go:Payload.MatchesMachine]` `[license.go:Payload.HasFeature]`
- `Product.Sign`, `Product.Verify`, `Product.Parse`, `Product.Validate`. `[license.go:Product.Sign]` `[license.go:Product.Verify]` `[license.go:Product.Parse]` `[license.go:Product.Validate]`
- `DecodePublicKey`, `DecodeKeys`: read the public keys linked into a build. `[license.go:DecodePublicKey]` `[license.go:DecodeKeys]`
- `ErrMalformed`, `ErrSignature`, `ErrProduct`, `ErrWrongMachine`, `ErrNoKey`, `ErrOlder`. `[license.go:ErrMalformed]` `[license.go:ErrSignature]` `[license.go:ErrProduct]` `[license.go:ErrWrongMachine]` `[license.go:ErrNoKey]` `[manager.go:ErrOlder]`
- `Product.Fingerprint`, `Product.HashMachineID`, `ValidFingerprint`, `NormalizeFingerprint`, `FormatFingerprint`. `[fingerprint.go:Product.Fingerprint]` `[fingerprint.go:Product.HashMachineID]` `[fingerprint.go:ValidFingerprint]` `[fingerprint.go:NormalizeFingerprint]` `[fingerprint.go:FormatFingerprint]`
- `Trial`, `Product.NewTrial`, `Product.TrialValid`, `Product.TrialEnds`. `[trial.go:Trial]` `[trial.go:Product.NewTrial]` `[trial.go:Product.TrialValid]` `[trial.go:Product.TrialEnds]`
- `Product.Evaluate(Input) Status`, `Status.HasFeature`, `ErrorCode`, and `State`: `disabled`, `licensed`, `trial`, `trial_expired`, `expired`, `support_expired`. `[status.go:Product.Evaluate]` `[status.go:Input]` `[status.go:Status]` `[status.go:State]` `[status.go:Status.HasFeature]` `[status.go:ErrorCode]`
- `NewManager(Options)`, and `Manager` with `Enabled`, `EnsureTrial`, `Touch`, `Status`, `Forget`, `Activate`. `[manager.go:NewManager]` `[manager.go:Options]` `[manager.go:Manager]`
- `Store`, `Record`: what the application implements and saves. `[manager.go:Store]` `[manager.go:Record]`

### Invariants
- Once licences are sold, never change a product's `Name`, `Format`, `SignContext`, `FingerprintSalt` or `TrialSalt`. `[product.go:Config]`
- `New` panics on an empty fixed value or a negative period. `[product.go:New]`
- `Verify` checks the signature before the fields, and does not check dates or the machine. `[license.go:Product.Verify]`
- Never grant anything on the result of `Parse`: it does not check the signature. `[license.go:Product.Parse]`
- An empty `Features` list means every feature. `[license.go:Payload.HasFeature]`
- Without a licence in effect, `Status.HasFeature` is true for every feature. `[status.go:Status.HasFeature]`
- With `RequireMachine` off, a licence without fingerprints works on every machine, and `Sign` does not check the fingerprints it is given. `[product.go:Config.RequireMachine]` `[license.go:Payload.MatchesMachine]` `[license.go:Product.Validate]`
- A licence file over 64 KiB is malformed. Spaces and a byte order mark around the text are ignored. `[license.go:maxFileSize]` `[license.go:Product.parse]`
- `Sign` returns an error for a private key of the wrong length. `[license.go:Product.Sign]`
- The fingerprint is empty while the OS gives no machine ID: a failed read is tried again on the next call, a good one is kept. `[fingerprint.go:Product.Fingerprint]` `[fingerprint.go:remember]`
- `Evaluate` reads no clock, store or machine ID: they all come in through `Input`. `[status.go:Input]` `[status.go:Product.Evaluate]`
- Rules are judged at the later of `Now` and `LastSeen`; a clock more than `ClockSlack` behind makes any enabled state read-only. `[status.go:Product.Evaluate]`
- `expires_at` and `support_until` include their last day. `[license.go:Payload]` `[status.go:Product.evaluate]`
- A trial record that fails its check, or starts more than `ClockSlack` in the future, is tampered: it counts as expired and read-only, and never becomes export-only. `[status.go:Product.evaluate]`
- `support_expired` never becomes export-only either, and no state does when `ReadOnlyDays` is 0. `[status.go:Product.evaluate]` `[status.go:Product.exportStage]`
- A licence that is invalid or bound to another machine is not in effect: the trial rules apply. `[status.go:Product.evaluate]`
- A missing trial record counts as a trial that starts now, so call `EnsureTrial` on every start. For a database already in use, its `start` function must return an earlier time. `[status.go:Input.Trial]` `[manager.go:Manager.EnsureTrial]`
- A blank main key turns licensing off, and the other keys are then not checked. Otherwise a malformed key is an error; so is a malformed build date, always. The application must not start on such an error. `[manager.go:NewManager]` `[license.go:DecodeKeys]`
- `Store.Update` must load, edit and save in one transaction, return an error of `edit` as it is and save nothing then, and may run `edit` again. An empty database is a zero `Record`, not an error, and times need a precision of a second. `[manager.go:Store]`
- The `Manager` never holds its mutex while the store works. `[manager.go:Manager.Status]`
- Callers of `Manager.Status` share what the result points to, such as `License`: read it, never change it. `[manager.go:Manager.Status]`
- A result read before a `Forget` is not cached. `[manager.go:Manager.gen]`
- `Touch` never moves the clock mark back. Only a first or newer licence can, through `Activate`, which also moves the mark forward to the licence's issue time. `[manager.go:Manager.Touch]` `[manager.go:Manager.Activate]` `[manager.go:correctMark]`
- `Activate` refuses a licence issued before the stored one. Stored text that cannot be parsed counts as no licence. `[manager.go:Manager.Activate]`
- On an error from `Manager.Status`, refuse what a read-only application would. `[manager.go:Manager.Status]`

### Side Effects
- Reads the machine ID until it gets one, then keeps it for the life of the process: a file on Linux, the registry on Windows, the `ioreg` command on macOS. `[fingerprint.go:thisMachine]` `[machine_linux.go:machineID]` `[machine_windows.go:machineID]` `[machine_darwin.go:machineID]`
- `EnsureTrial`, `Touch` and `Activate` write through the application's `Store`. `[manager.go:Manager.EnsureTrial]` `[manager.go:Manager.Touch]` `[manager.go:Manager.Activate]`
- `Manager.Status` keeps its result in memory for up to a minute. `[manager.go:cacheTTL]`
- `NewTrial` uses the system's random source. `[trial.go:Product.NewTrial]`

## Subdirectories & System Boundaries
- online: [./online/CLAUDE.md](./online/CLAUDE.md) - the application's client for the licence server.
- seller: [./seller/CLAUDE.md](./seller/CLAUDE.md) - signing keys, licence IDs, plans and checks for the seller's tools.
- server: [./server/CLAUDE.md](./server/CLAUDE.md) - the seller's licence server and customer list.
- internal: [./internal/CLAUDE.md](./internal/CLAUDE.md) - helpers private to this module.
- docs: [./docs/CLAUDE.md](./docs/CLAUDE.md) - the newcomer's guide and its generator.

## Global Invariants
- Shipped applications may import the root package and `online`, never `seller` or `server`. `[seller/seller.go:package seller]` `[server/server.go:package server]`
- Data written by v0.1.0 must stay valid. If a test in `compat_test.go` fails, fix the code, never the recorded values. `[compat_test.go:v010Licence]`
- The module has no dependencies outside the standard library. `[go.mod:module]`
- It must build without cgo for Linux and Windows. `[.github/workflows/ci.yml:CGO_ENABLED]`
- After a code change, update the notes in `docs/onboarding` and rebuild the guide in the same change. `[docs/onboarding/build.py:notes]`
- Never commit signing keys, customers' licence files or a customer list. `[.gitignore:*.key]` `[.gitignore:*.license]` `[.gitignore:customers.json*]`

## Global Side Effects
- Network: only `online` sends requests, and only `server` provides an HTTP handler. `[online/online.go:Client.ask]` `[server/server.go:Server.Handler]`
- Files written: signing keys by `seller`; the customer list and its lock file by `server`. `[seller/seller.go:CreateKey]` `[server/registry.go:Registry.Edit]`
- The root package writes no files; it saves only through the application's `Store`. `[manager.go:Store]`

## System Verification
- Run: `go test ./...`
- CI runs `go vet ./...` and the tests on Linux, Windows and macOS. On Linux it also runs `gofmt -l .`, the tests with `-race`, builds with `CGO_ENABLED=0`, and a build of the guide that must equal the committed one. `[.github/workflows/ci.yml:test]` `[.github/workflows/ci.yml:check]`
