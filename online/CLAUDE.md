# online

## Overview
The application's side of online activation: a small HTTP client that asks the seller's [licence server](../server/CLAUDE.md) for a licence file. It returns text only; it does not verify or store it.

## Interface
- `Client{URL, Fingerprint, Version, HTTP}`: one licence server; a nil `HTTP` means `http.DefaultClient`. `[online.go:Client]`
- `Client.Activate(ctx, code) (string, error)`: gets a licence for an activation code and registers this machine. `[online.go:Client.Activate]`
- `Client.Renew(ctx, licenseID) (string, error)`: gets the current licence of a registered machine. `[online.go:Client.Renew]`
- `ErrOffline`: the server could not be reached or did not answer like one. `[online.go:ErrOffline]`
- `ServerError{Status, Code, Message}`: a refusal; `Code` holds a `server.Reason` value, or "" from an older server. `[online.go:ServerError]`

## Invariants
- The returned text is unverified: pass it to `licensing.Manager.Activate` before relying on it. `[online.go:Client.Activate]` `[online.go:Client.Renew]`
- A blank URL, a transport failure, an answer that is not JSON, and JSON without a licence, error or code all wrap or equal `ErrOffline`; check with `errors.Is`. A transport failure wraps its cause too, such as `context.Canceled`. `[online.go:Client.ask]`
- A JSON answer with an error or a code, and no licence with status 200, is a `*ServerError`. `[online.go:Client.ask]`
- A URL that cannot be parsed gives a plain error, neither `ErrOffline` nor `*ServerError`. `[online.go:Client.ask]`
- On `ErrOffline`, the application keeps its current licence. `[online.go:ErrOffline]`
- The paths and JSON field names must match the `server` package. `[online.go:Client.ask]` `[../server/server.go:request]` `[../server/server.go:Server.Handler]` `[../server/server.go:Server.refuse]`

## Side Effects
- Sends one HTTP POST to `/v1/activate` or `/v1/renew` with the code or licence ID, the fingerprint and the app version. `[online.go:Client.ask]`
- Gives up after 20 seconds, or sooner if the caller's context ends, and reads at most 64 KiB of the answer. `[online.go:Client.ask]`

## Verification
- Run: `go test ./...` from the repository root. The client is tested together with the server in `server/server_test.go`.
