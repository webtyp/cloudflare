# Architecture — webtyp/cloudflare

The Go/WASM runtime for Cloudflare Workers. This repo is the **library half** extracted from `webtyp/goflare` — `goflare` keeps the build/deploy CLI and imports this repo only for the runtime it ships inside every Worker.

## Why the split

`webtyp/goflare` mixed two lifecycles in one module:

1. **Runtime** — code that compiles into every deployed Worker (`edge/`, `workers/`, `d1/`, `r2/`, `log/`). Its surface must be stable: every change ships inside a 1 MB-capped binary, for every consumer, at once. Env is `webtyp/env` (auto-tag `!wasm`=`os`+`.env`, `wasm`=`context.env`).
2. **Tooling** — CLI that builds and deploys (`goflare.go`, `build.go`, `javascripts.go`, `assets.go`, `cloudflare.go` API client, `config.go`, `mode.go`, `devserver/`). It changes constantly and legitimately uses `os/exec`, file I/O, HTTP — none of which may ever reach the runtime side.

Build tags kept them from cross-importing by accident, but one module meant one `go.mod`, one release cadence, and one directory to understand. Splitting makes the separation structural.

## Packages

| Package | Build tag | Role |
|---|---|---|
| `edge/` | `//go:build wasm` | Router adapter on top of `workers/` (`router.Router` → `workers.Handle`). Compiles middleware once (`compile()`), gates via `Validate()`/`allows()`, dispatches via `Dispatch()`/`Serve()`. Route matching, pattern validation, and route ordering rules are owned by `webtyp/router` and applied here so `httpd` and the edge router stay aligned via its conformance suite. |
| `workers/` | `//go:build wasm` | JS↔Go bridge (`Request`/`Response` ↔ JS `Request`/`Response` via `syscall/js`). Owns the isolate handshake (`Handle()`/`Ready()` via `context.binding`). |
| `d1/` | `//go:build wasm` | D1 adapter (`storage.Compiler` + `storage.Conn` over `context.env` binding) for `webtyp/orm`. |
| `r2/` | `//go:build wasm` | R2 bucket adapter over `context.env` binding (`Put`/`Get`/`Delete`/`List`). `r2.NewFiles(bucket)` is the `files.Store` of an app deployed on Workers; append is read-modify-write. |
| `log/` | `//go:build wasm` | Minimal edge logging — `Reject` (4xx), `Fail` (5xx), `Panic` (recovered at request boundary). |
| `assets/` | `//go:build !wasm` | JS half of the runtime (`worker.mjs`, the main module that imports the goesm output as `app.js`) embedded for `goflare` (`assets/embed.go`). `!wasm`-tagged — a Worker never reads its own source as data. |

## Isolate lifecycle — the contract

A Worker's Go instance is started **once per isolate**, not per request (fixed 2026-08-25, `goflare` v0.5.15). Two invariants keep it true — see `AGENTS.md`:

1. **One Go instance, one context.** The edge is a goesm ES Module (`app.js`, no WebAssembly); `assets/worker.mjs` imports it once, on the first event, with `globalThis.context = {env, connect, binding}`. Coordinate only through `context.binding`, never another `globalThis` slot.
2. **`main()` must signal readiness or fail loudly.** `start()` races `binding.ready()` against `startTimeoutMs`, so a `main()` that returns early (missing binding/secret) fails with a named error instead of hanging every request with nothing logged.

## JS runtime bundling

`assets/worker.mjs` (`fetch`/`scheduled`/`queue` + `export default`, startup once per isolate) is the JS half of the Go contract. It lives here, not in `goflare`, and is exposed via `assets/embed.go` (`WorkerMJS`, `AppModule`): `goflare` uploads it as the main module `edge.js` and the goesm output of `web/edge` as `app.js`.

`__GOFLARE_VERSION__` in `worker.mjs` is left as text; `goflare`'s bundler does the substitution.

## Request decoding on the edge

`wasmContext.Decode` follows `router.DecodeArgs`: a GET is decoded from its query (`router.QueryOf` over the request URL), every other method from its JSON body. `Path()` is the pathname only and `RawQuery()` is the query, because `Dispatch` matches routes on it.

The client address on the edge (`ctx.Value(RemoteAddr)`) comes from `CF-Connecting-IP`, which Cloudflare sets and a client cannot forge; `auth.ClientIP` reads it like any transport's remote address.

## Testing

```bash
go install webtyp.com/devflow/cmd/gotest@latest
gotest
```

`gotest` (see `webtyp/devflow/docs/GOTEST.md`) runs `go vet`, `go test -race -cover` y la suite WASM en un browser real vía `wasmbrowsertest` (auto-detectada por `//go:build wasm`, no por el backend `GOOS=js` del toolchain Go que acepta imports que TinyGo rechazaría). Concurrency bugs (shared-global handshake) no pueden tener un test timing-dependiente en browser — pruébalos estructuralmente (assert sobre el JS shipeado o comportamiento Go con `js.Value` fake).

**D1 against the real thing.** The fake `context.env` of the browser tests cannot reveal how D1 answers (it never returned a number for a bool, nor a `BLOB` as an array). `tests/d1docker/` runs the conformance suites of `webtyp/storage` and `webtyp/ddl` over `d1.NewEdge` against a **real local D1** (Miniflare/workerd) inside Docker: `tests/d1docker/run.sh`. It is its own Go module, so `gotest` of this repo never needs Docker.

No `internal/` folders.

## Project structure

```
cloudflare/
├── edge/               # router adapter
├── workers/            # JS↔Go bridge
├── d1/                 # D1 adapter
├── r2/                 # R2 adapter
├── log/                # edge logging
├── assets/             # JS runtime + embed.go
│   ├── worker.mjs
│   └── embed.go        # !wasm embed for tooling
├── tests/              # edge/workers/r2 conformance + runtime ABI tests
└── docs/
    ├── ARCHITECTURE.md
    └── LAST_PLAN_EXECUTED.md
```
