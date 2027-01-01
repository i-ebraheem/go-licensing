# server

## Overview
The seller's licence server for online activation, and the customer list behind it. A customer activates with a code, which registers the machine, and later renews by licence ID. Every licence it gives is an ordinary signed licence file. [online](../online/CLAUDE.md) is the application's side.

## Interface
- `Server{Product, Key, Registry, Message, Logf, Now}`: set the fields before calling `Handler`. `[server.go:Server]`
- `Server.Handler() http.Handler`: serves the routes below. `[server.go:Server.Handler]`

  | Route | Request fields | Success |
  |---|---|---|
  | `GET /v1/health` | none | `{"status":"ok"}` |
  | `POST /v1/activate` | `code`, `fingerprint`, `version` | `{"license":"…"}` |
  | `POST /v1/renew` | `license_id`, `fingerprint`, `version` | `{"license":"…"}` |

- A refusal by the activate and renew routes is `{"error":"…","code":"…"}`, where `code` is a `Reason`. `[server.go:Server.refuse]` `[server.go:statuses]`

  | Reason | HTTP status |
  |---|---|
  | `bad_request` | 400 |
  | `unknown_code`, `unknown_license` | 404 |
  | `disabled`, `not_registered` | 403 |
  | `machines` | 409 |
  | `too_many` | 429 |
  | `internal` | 500 |

- `Customer`, `Customers`: the seller's list. `[registry.go:Customer]` `[registry.go:Customers]`
- `Customers.ByCode(code)`, `Customers.ByLicense(id)`: find a customer, or nil. `[registry.go:Customers.ByCode]` `[registry.go:Customers.ByLicense]`
- `NewCode() string`: an activation code of 80 random bits, `XXXX-XXXX-XXXX-XXXX`. `[registry.go:NewCode]`
- `Registry{Path}`, with `Load` and `Edit`: the list in a JSON file. `[registry.go:Registry.Load]` `[registry.go:Registry.Edit]`

## Invariants
- Applications shipped to customers must not import this package. `[server.go:package server]`
- Use a signing key of its own for `Server.Key`, not the seller's main key. `[server.go:Server]`
- Applications must have the public key of `Server.Key` in `licensing.Options.Keys`, or they refuse its licences. `[../manager.go:Options.Keys]` `[../manager.go:Manager.Activate]`
- Change the list only through `Registry.Edit`, which holds the lock `<Path>.lock` while it loads, edits and saves. `[registry.go:Registry.Edit]`
- When `edit` returns an error, nothing is saved. `[registry.go:Registry.Edit]`
- Never call `Edit` inside `edit`: it blocks forever. `[registry.go:Registry.Edit]`
- A saved list keeps the owner, group and mode of the list before, as far as the OS allows: root hands it back to its owner, and another user needs a shared group. A first list goes to the owner of its folder with mode 0600. Not on Windows, where files follow their folder. `[registry.go:Registry.access]` `[access_unix.go:shareList]` `[access_other.go:shareList]`
- The lock file gets the same owner before the edit runs, so a failed edit does not lock the server out. Only those who may write the list may open it. `[registry.go:Registry.Edit]` `[access_unix.go:shareLock]`
- `shareLock` works on an open regular file, follows no link and skips a file with a second name, because root may run it in a folder that another user can write to. `[access_unix.go:shareLock]`
- Saving drops the fields of the file that `Customer` does not have. `[registry.go:Registry.Edit]`
- Saving is atomic: temporary file, sync, rename. `[registry.go:Registry.save]`
- A missing file is an empty list; a damaged file or a null entry is an error, and so is a blank `Path`. A byte order mark is ignored. `Edit` does not save a null entry either. `[registry.go:Registry.Load]` `[registry.go:Customers.check]`
- A blank code or licence ID never matches a customer. `[registry.go:Customers.ByCode]` `[registry.go:Customers.ByLicense]`
- Only activation registers a machine, up to `Customer.Machines`. A registered machine can activate again without using another place, and a disabled customer is always refused. `[server.go:register]`
- A machine stays registered when signing fails afterwards. `[server.go:Server.answer]`
- Each licence lists all of the customer's registered machines, not only the one that asks. `[server.go:Server.sign]`
- Fingerprints added to the list by hand may have any spelling; they are compared in normalized form. `[server.go:register]`
- A wrong `Plan` or `Until` in the list shows only when signing, as `internal`. `[server.go:Server.sign]`
- `Server.Now` sets the clock of the failure limit and `LastSeen`, not a licence's issue time. `[server.go:Server.Now]`
- An address with 10 unknown codes or licence IDs within 10 minutes is refused until that window ends. IPv6 clients count per /64. `[server.go:maxFails]` `[server.go:failWindow]` `[server.go:Server.blocked]` `[server.go:clientAddr]`
- At most 10,000 addresses are counted; one more clears all counts. `[server.go:maxAddrs]` `[server.go:Server.failed]`
- `X-Forwarded-For` counts only when the connection comes from a loopback, private, link-local or `100.64.0.0/10` address or a Unix socket, and then only its last entry, if that is an IP address. `[server.go:clientAddr]` `[server.go:shared]`
- Request bodies are read up to 4 KiB. `[server.go:Server.answer]`
- The handler speaks plain HTTP: put HTTPS in front. `[server.go:Server.Handler]`

## Side Effects
- `Registry.Edit` creates `<Path>.lock` and replaces the customer file. `[registry.go:Registry.Edit]` `[registry.go:Registry.save]`
- Each accepted activation or renewal updates `Customer.LastSeen`, even if signing then fails; a machine's first activation also adds its fingerprint. `[server.go:Server.answer]` `[server.go:register]`
- Failure counts are kept in memory only and are lost on restart. `[server.go:Server.failed]`
- `Logf` gets a line per licence given (licence ID, company, fingerprint, plan, date, app version) and per internal error. `[server.go:Server.answer]`

## Verification
- Run: `go test ./...` from the repository root.
