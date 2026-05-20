# carbon-calc — Project Plan

A browser-only calculator web app. The user pastes/types text, the app parses it
into a structured form, runs a calculator function over it, and renders the
result. Output can be plain text, HTML, or a comparison summary between two
entries. The actual calculator math and the final output format are intentionally
deferred — this plan focuses on building the shell and the seams so those pieces
can drop in later without rework.

## Goals

- Accept free-form **text input** in the browser (no backend).
- **Parse** that text into a validated, structured intermediate representation (IR).
- Run a **pluggable calculator function** over the IR (developed later).
- **Render** the result as text, HTML, or a two-entry comparison (chosen later).
- Keep every "to be determined later" piece behind a stable interface.

## Non-goals (for now)

- No server, API, database, or auth — everything runs client-side.
- No real calculation domain logic yet (a placeholder calculator stands in).
- No final decision on output format — all three paths are kept open.

## Architecture: a four-stage pipeline

```
text ──▶ Parser ──▶ ParsedInput ──▶ Calculator ──▶ CalcResult ──▶ Renderer ──▶ output
        (validate)     (IR)         (pluggable)                   (pluggable)   (text/html)
```

Each stage depends only on the stage interface, not the implementation. The two
"future" pieces — the calculator and the renderer — are looked up from a
**registry** so new ones can be added without touching the pipeline or UI.

### Stages

1. **Input capture** — one textarea in single mode; two in comparison mode. A
   mode toggle switches between them.
2. **Parser** — turns raw text into `ParsedInput`, or returns structured parse
   errors. Format-agnostic to start (see "Parsing approach").
3. **Calculator** — a pure function `(ParsedInput) => CalcResult`. This is the
   "future developed calculator function." The app only knows the interface.
4. **Renderer** — a strategy that turns a result (or a pair of results) into
   `RenderedOutput`. Text, HTML, and Comparison are three implementations.
5. **Output** — the rendered content is written to the result pane.

## Core interfaces (TypeScript)

These are the contracts that let the deferred pieces be built independently.
Names are indicative; exact shapes firm up in M1.

```ts
// A successful parse yields data; a failed one yields errors.
type ParseResult =
  | { ok: true; input: ParsedInput }
  | { ok: false; errors: ParseError[] };

interface ParsedInput {
  // Structured IR produced from the raw text. Starts as a simple
  // key/value record; can grow into a richer model later.
  fields: Record<string, string | number>;
  raw: string;
}

interface CalcResult {
  // Whatever a calculator produces. Kept generic so any future
  // calculator fits. Renderers read from this.
  values: Record<string, number | string>;
  meta?: Record<string, unknown>;
}

interface Calculator {
  id: string;            // registry key, e.g. "placeholder"
  label: string;         // shown in the UI
  calculate(input: ParsedInput): CalcResult;
}

interface RenderedOutput {
  format: "text" | "html";
  content: string;       // text body, or HTML string
}

interface Renderer {
  id: string;            // "text" | "html" | "comparison"
  label: string;
  render(results: CalcResult[]): RenderedOutput; // 1 result, or 2 for comparison
}
```

The pipeline composes these:

```ts
function run(text: string, calc: Calculator, renderer: Renderer): RenderedOutput | ParseError[];
```

## Proposed file layout

```
.
├── index.html
├── plan.md
├── README.md
├── package.json
├── tsconfig.json
├── vite.config.ts
├── .flox/env/manifest.toml      # dev environment (Node toolchain)
└── src/
    ├── main.ts                  # bootstrap + wire UI to pipeline
    ├── ui/
    │   ├── app.ts               # DOM scaffolding, mode toggle, render selection
    │   └── inputs.ts            # single / comparison input components
    ├── core/
    │   ├── types.ts             # the interfaces above
    │   ├── parser.ts            # text → ParsedInput
    │   ├── pipeline.ts          # parse → calculate → render
    │   └── registry.ts          # register/look up calculators + renderers
    ├── calculators/
    │   ├── index.ts             # registers available calculators
    │   └── placeholder.ts       # stub so the app runs end-to-end today
    ├── renderers/
    │   ├── text.ts
    │   ├── html.ts
    │   └── comparison.ts        # diff/delta summary across two results
    └── styles.css
```

## Parsing approach

Start simple and well-documented, then evolve:

- **v1**: line-based `key: value` (or `key = value`) pairs → `fields` record.
  Blank lines and `#` comments ignored. Unknown/odd lines become structured
  parse errors with line numbers.
- Keep the parser isolated so it can later be swapped for a real grammar
  (tokenizer + parser) without changing downstream stages.

## Output modes

- **Single**: one input → one `CalcResult` → text or HTML render.
- **Comparison**: two inputs → two `CalcResult`s → comparison renderer produces a
  side-by-side / delta summary (per-field difference, percentage change).

The renderer is chosen in the UI; comparison mode simply feeds two results to the
comparison renderer.

## Extensibility seams (the deferred pieces)

- **New calculator**: implement `Calculator`, register it in `calculators/index.ts`.
  No pipeline or UI changes needed.
- **New output format**: implement `Renderer`, register it. It appears in the
  format selector automatically.
- **Comparison logic**: lives entirely in `comparison.ts`; can grow from a flat
  delta table to richer summaries without affecting other stages.

## Tech stack (recommended)

- **TypeScript** — typed interfaces are the backbone of the pluggable design.
- **Vite** — fast dev server + static build; zero backend, deploys as static files.
- **Vanilla DOM** for the UI initially — keeps it light; a framework can be
  introduced later behind the `ui/` layer if needed.
- **Vitest** — unit tests for parser, pipeline, and renderers.
- **flox** — reproducible dev environment (Node toolchain). See README.

## Milestones

- **M0 — Scaffold**: flox env + Vite/TS + `index.html`, empty pipeline, placeholder
  calculator. App runs and echoes parsed input. *(unblocks everything)*
- **M1 — Parser**: IR, line-based parser, validation, parse-error reporting, tests.
- **M2 — Renderers**: text + HTML renderers, format selector in UI.
- **M3 — Comparison**: two-input mode + comparison renderer (delta summary).
- **M4 — Real calculator**: plug in the actual calculator function(s) via the
  registry. *(the "future developed" math)*
- **M5 — Polish**: styling, error UX, optional `localStorage` persistence, static
  build/deploy.

## Testing strategy

- Parser: fixture-driven (valid inputs, malformed inputs, edge cases).
- Pipeline: parse → calculate → render wiring with the placeholder calculator.
- Renderers: snapshot the `RenderedOutput` for known `CalcResult`s.
- Calculators are pure functions, tested independently through the interface.

## Open questions (to resolve as the deferred pieces land)

- Exact input text format / grammar beyond v1 key/value.
- The calculator domain and its math (e.g. carbon factors and units).
- Default output format, and where the comparison summary is surfaced.
- Whether comparison is strictly two entries or eventually N.
