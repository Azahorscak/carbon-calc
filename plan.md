# carbon-calc — Project Plan

A browser-only calculator web app written in **Go, compiled to WebAssembly**.
The user pastes/types text, the app parses it into a structured form, runs a
calculator function over it, and renders the result. Output can be plain text,
HTML, or a comparison summary between two entries. The actual calculator math and
the final output format are intentionally deferred — this plan builds the shell
and the seams so those pieces drop in later without rework.

The Go code follows the idiomatic interface + registry + typed-handler style of
[`golang/website/cmd/adminapp/main.go`](https://github.com/golang/website/blob/master/cmd/adminapp/main.go):
small composable units behind interfaces, a registry for pluggable
implementations, and (for local dev only) a `//go:embed`-backed `net/http` static
server in the same shape as that file's `main()`.

## Goals

- Accept free-form **text input** in the browser.
- **Parse** it into a validated, structured intermediate representation (IR).
- Run a **pluggable calculator function** over the IR (developed later).
- **Render** the result as text, HTML, or a two-entry comparison (chosen later).
- Run **entirely in the browser** via WASM — no calculation backend.
- Keep every "to be determined later" piece behind a stable Go interface.

## Non-goals (for now)

- No calculation backend — all parse/calculate/render runs client-side in WASM.
- No real calculation domain logic yet (a placeholder calculator stands in).
- No final decision on output format — all three paths are kept open.
- The `cmd/serve` static server is a **dev convenience only** (browsers can't
  `fetch` a `.wasm` over `file://`); production is static hosting.

## Architecture: a four-stage pipeline (compiled to WASM)

```
            ┌──────────────────────── WASM module (Go) ───────────────────────┐
text ──▶ JS │ Parser ──▶ ParsedInput ──▶ Calculator ──▶ CalcResult ──▶ Renderer│──▶ output
  (textarea)│ (validate)    (IR)         (pluggable)                  (pluggable)│  (text/html)
            └──────────────────────────────────────────────────────────────────┘
```

Browser JS captures input and calls a function the WASM module exports via
`syscall/js`. Inside Go, each stage depends only on an interface, and the two
"future" pieces — calculator and renderer — are looked up from a **registry**, so
new ones are added without touching the pipeline or the JS glue.

### Stages

1. **Input capture (JS/DOM)** — one textarea in single mode; two in comparison
   mode, with a mode toggle and an output-format selector.
2. **WASM boundary (`syscall/js`)** — a single `window.carbonCalc` namespace
   exposing `run(reqJSON)` and `compare(reqJSON)`. Each takes a JSON request
   string and returns a **Promise** that resolves with a JSON response
   (`{format, content}` or `{errors}`). Go never touches the DOM. See the
   dedicated section below for the rationale and rejected alternatives.
3. **Parser (Go)** — `text → ParsedInput`, or structured parse errors.
4. **Calculator (Go)** — pure `Calculate(ParsedInput) (CalcResult, error)`. The
   "future developed calculator function." App only knows the interface.
5. **Renderer (Go)** — strategy turning a result (or a pair) into
   `RenderedOutput`. Text, HTML, and Comparison are three implementations.
6. **Output (JS/DOM)** — writes the rendered text/HTML into the result pane.

## Core interfaces (Go)

These are the contracts that let the deferred pieces be built independently.
Names are indicative; exact shapes firm up in M1.

```go
package calc

// ParsedInput is the structured IR produced from raw text. Starts as a simple
// key/value record; can grow into a richer model later.
type ParsedInput struct {
	Fields map[string]string
	Raw    string
}

type ParseError struct {
	Line int
	Msg  string
}

// CalcResult is whatever a calculator produces — kept generic so any future
// calculator fits. Renderers read from it.
type CalcResult struct {
	Values map[string]any
	Meta   map[string]any
}

type RenderedOutput struct {
	Format  string // "text" | "html"
	Content string
}

// Calculator is the deferred "future developed" math, behind an interface.
type Calculator interface {
	ID() string
	Label() string
	Calculate(in ParsedInput) (CalcResult, error)
}

// Renderer turns one result (or two, for comparison) into output.
type Renderer interface {
	ID() string
	Label() string
	Render(results []CalcResult) (RenderedOutput, error)
}
```

A registry holds the pluggable implementations:

```go
func RegisterCalculator(c Calculator)
func Calculator(id string) (Calculator, bool)
func RegisterRenderer(r Renderer)
func Renderer(id string) (Renderer, bool)
```

The pipeline composes them:

```go
func Run(text, calcID, rendererID string) (RenderedOutput, []ParseError, error)
func Compare(textA, textB, calcID string) (RenderedOutput, []ParseError, error)
```

## Proposed file layout

```
.
├── go.mod
├── plan.md
├── README.md
├── Makefile                     # build wasm, copy wasm_exec.js, run dev server
├── .flox/env/manifest.toml      # dev environment (Go toolchain)
├── index.html                   # loads wasm_exec.js + main.wasm, hosts the UI
├── web/
│   ├── app.js                   # browser glue: read input → call WASM → show output
│   ├── styles.css
│   └── wasm_exec.js             # copied from $(go env GOROOT)/lib/wasm
├── cmd/
│   ├── wasm/main.go             # WASM entrypoint: register js.Funcs, wire pipeline
│   └── serve/main.go            # dev-only //go:embed static server (adminapp pattern)
└── internal/
    ├── calc/
    │   ├── types.go             # the interfaces above
    │   ├── parser.go            # text → ParsedInput
    │   ├── pipeline.go          # Run / Compare
    │   └── registry.go          # register + look up calculators/renderers
    ├── calculators/
    │   ├── register.go          # registers available calculators
    │   └── placeholder.go       # stub so the app runs end-to-end today
    └── renderers/
        ├── text.go
        ├── html.go
        └── comparison.go        # diff/delta summary across two results
```

## WASM boundary

This is the one part of the design that's expensive to change later: the Go core
and the JS glue are easy to rewrite, but the *contract* between them calcifies as
both sides come to depend on it. The decisions below are deliberate; the rejected
alternatives and their tradeoffs are recorded so we don't relitigate them.

### The contract

`cmd/wasm/main.go` registers a single namespace object, signals readiness, and
blocks so the callbacks stay live:

```go
func main() {
	js.Global().Set("carbonCalc", js.ValueOf(map[string]any{
		"run":     js.FuncOf(run),     // (reqJSON string) → Promise<respJSON>
		"compare": js.FuncOf(compare), // (reqJSON string) → Promise<respJSON>
	}))
	// Tell JS the module is wired up before any call is made.
	if cb := js.Global().Get("onCarbonCalcReady"); cb.Type() == js.TypeFunction {
		cb.Invoke()
	}
	select {} // keep the module alive for callbacks
}
```

Each exported function is **Promise-returning**: the handler kicks off the work in
a goroutine and resolves/rejects, so the UI thread never blocks and we never block
inside a `js.FuncOf` callback (which can deadlock):

```go
func run(this js.Value, args []js.Value) any {
	reqJSON := args[0].String()
	return newPromise(func(resolve, reject func(any)) {
		go func() {
			respJSON, err := handleRun(reqJSON) // pure: JSON in, JSON out
			if err != nil {
				reject(err.Error())
				return
			}
			resolve(respJSON)
		}()
	})
}
```

**Marshaling is JSON at the edge.** JS sends a JSON request string; `handleRun`
unmarshals into real Go structs, calls `calc.Run(...)`, and marshals the response
back. The `internal/calc` core works only with Go types — never `js.Value` — so it
stays pure, portable (reusable from a CLI or tests), and unit-testable without a
WASM runtime. The thin `cmd/wasm` adapter is the only place that knows about
`syscall/js`.

**Go returns data; JS owns the DOM.** `web/app.js` instantiates the module
(`new Go()` from `wasm_exec.js`, `WebAssembly.instantiateStreaming`), defines
`window.onCarbonCalcReady` before instantiating, then on input calls
`carbonCalc.run(JSON.stringify(req))`, awaits the Promise, and writes the returned
`{format, content}` into the result pane. Go never reads inputs or writes output
nodes itself.

**Toolchain: standard Go to start.** `GOOS=js GOARCH=wasm` gives full stdlib and
reflection, so `encoding/json` works out of the box. The cost is a large `.wasm`
(~2 MB+, smaller gzipped) and a slower first load. TinyGo would shrink and speed
that up, but with reduced stdlib, partial reflection (can break `encoding/json`),
and minor `syscall/js` differences — so we only revisit it if load time becomes a
real complaint.

### Decisions and rejected alternatives

| Axis | Decision | Rejected alternative & why |
| --- | --- | --- |
| Call convention | **Promise-returning** funcs | Synchronous return — fewer lines, but blocks the UI thread and forbids any blocking work inside the callback (deadlock risk). Hard to retrofit once JS depends on it. |
| Marshaling | **JSON string at the edge** | `map[string]any` + `js.ValueOf` — no serialization, but only fixed types convert and unsupported ones *panic at runtime* as `CalcResult.Values` grows. Not unit-testable without WASM. |
| DOM access | **JS owns the DOM; Go returns data** | Go manipulates the DOM via `syscall/js` — fewer JS lines, but couples the core to the browser, is verbose/fragile, and kills reuse + testability of `internal/calc`. |
| Namespace | **One `window.carbonCalc` object + ready signal** | Multiple `window` globals — pollutes the global scope and gives JS no signal for when the funcs exist (call-before-ready races). |
| Toolchain | **Standard Go** | TinyGo — much smaller/faster binary, but reduced stdlib, partial reflection (risks `encoding/json`), and `syscall/js` quirks. Revisit only if load time hurts. |

A Web Worker (run the WASM off the main thread, talk via `postMessage`) is the
next step up if the calculator ever gets heavy — overkill now, but the
Promise-based contract above makes moving there later painless. Tracked under
*Open questions*.

## Parsing approach

Start simple and well-documented, then evolve:

- **v1**: line-based `key: value` (or `key = value`) pairs → `Fields`. Blank lines
  and `#` comments ignored. Odd lines become structured `ParseError`s with line
  numbers.
- The parser is isolated so it can later be swapped for a real grammar
  (tokenizer + parser) without changing downstream stages.

## Output modes

- **Single**: one input → one `CalcResult` → text or HTML render.
- **Comparison**: two inputs → two `CalcResult`s → comparison renderer produces a
  side-by-side / delta summary (per-field difference, percentage change).

## Extensibility seams (the deferred pieces)

- **New calculator**: implement `Calculator`, register it in
  `internal/calculators/register.go`. No pipeline or JS changes needed.
- **New output format**: implement `Renderer`, register it; it appears in the
  format selector.
- **Comparison logic**: lives entirely in `renderers/comparison.go`; can grow
  without touching other stages.

## Tech stack

- **Go** — interfaces + registry are the backbone of the pluggable design.
- **WebAssembly** (`GOOS=js GOARCH=wasm`) — runs the whole pipeline in the browser.
- **`syscall/js`** — the JS ↔ Go boundary.
- **Vanilla JS/DOM** glue + `wasm_exec.js` (from the Go toolchain) — no JS build step.
- **`net/http` + `//go:embed`** — dev-only static server, mirroring the linked
  `adminapp` pattern. Production is any static host.
- **`go test`** — unit tests for parser, pipeline, renderers, calculators.
- **flox** — reproducible Go toolchain. See README.

## Milestones

- **M0 — Scaffold**: flox env (Go), `go.mod`, `cmd/wasm` + `cmd/serve`,
  `index.html` + `app.js`, empty pipeline, placeholder calculator. App builds to
  WASM, serves, and echoes parsed input. *(unblocks everything)*
- **M1 — Parser**: IR, line-based parser, validation, parse-error reporting, tests.
- **M2 — Renderers**: text + HTML renderers, format selector in the UI.
- **M3 — Comparison**: two-input mode + comparison renderer (delta summary).
- **M4 — Real calculator**: plug in the actual calculator function(s) via the
  registry. *(the "future developed" math)*
- **M5 — Polish**: styling, error UX, optional `localStorage` persistence, static
  deploy (e.g. GitHub Pages).

## Testing strategy

- Parser: table-driven tests (valid, malformed, edge cases).
- Pipeline: `Run`/`Compare` wiring with the placeholder calculator.
- Renderers: golden-output tests for known `CalcResult`s.
- Calculators are pure functions, tested independently through the interface.
- Everything under `internal/` is plain Go and testable without WASM; the WASM
  layer stays a thin adapter.

## Open questions (to resolve as the deferred pieces land)

- Exact input text format / grammar beyond v1 key/value.
- The calculator domain and its math (e.g. carbon factors and units).
- Default output format, and where the comparison summary is surfaced.
- Whether comparison is strictly two entries or eventually N.
- Whether to move the WASM module into a Web Worker (off the main thread) — only
  if the calculator becomes heavy; the Promise-based boundary keeps this cheap.
- Whether to switch the toolchain to TinyGo for binary size / load time, once the
  real calculator's stdlib needs are known.
