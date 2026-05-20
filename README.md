# carbon-calc

A browser-only calculator web app written in **Go and compiled to WebAssembly**.
Text goes in, gets parsed into a structured form, runs through a calculator
function, and is rendered back as text, HTML, or a comparison between two entries.
All computation runs client-side in the browser — there is no calculation backend.

See [`plan.md`](./plan.md) for the architecture and roadmap.

> Status: planning / scaffold. The calculator math and final output format are
> intentionally deferred — see the milestones in `plan.md`.

## Prerequisites

- [flox](https://flox.dev) — provides the development environment (Go toolchain).
  Go comes from the flox environment, so flox is the only thing you install on
  your machine.

## Getting started

```sh
flox activate                                      # enter the dev env (Go toolchain)
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" web/   # one-time: Go's JS support shim
GOOS=js GOARCH=wasm go build -o web/main.wasm ./cmd/wasm   # build the WASM module
go run ./cmd/serve                                 # static dev server; open the printed URL
```

`flox activate` reads [`.flox/env/manifest.toml`](./.flox/env/manifest.toml) and
drops you into a shell with the pinned Go toolchain. Run `exit` to leave it.

The `cmd/serve` server only serves the static files (`index.html`, `web/`) over
HTTP — browsers can't `fetch` a `.wasm` over `file://`. It does no calculation;
any static file server works just as well. Production is plain static hosting.

## Common commands

Run these from inside `flox activate`:

| Command                                                   | What it does                          |
| --------------------------------------------------------- | ------------------------------------- |
| `GOOS=js GOARCH=wasm go build -o web/main.wasm ./cmd/wasm`| Build the WASM module                 |
| `go run ./cmd/serve`                                      | Serve the app locally for development |
| `go test ./...`                                           | Run unit tests                        |
| `go vet ./...`                                            | Static checks                         |

(A `Makefile` will wrap the build + copy + serve steps — see `plan.md`.)

## Project layout

```
cmd/
  wasm/main.go     WASM entrypoint: exports the pipeline to JS via syscall/js
  serve/main.go    dev-only static server (//go:embed), mirrors the adminapp pattern
internal/
  calc/            types (interfaces), parser, pipeline, registry
  calculators/     pluggable calculator functions (placeholder for now)
  renderers/       text / html / comparison output
web/               app.js, styles.css, wasm_exec.js, main.wasm (built)
index.html         loads wasm_exec.js + main.wasm and hosts the UI
```

The pipeline is `text → parse → calculate → render`, all in Go/WASM. New
calculators and output formats register themselves and need no changes to the
pipeline or JS glue — see `plan.md` for the interfaces.
