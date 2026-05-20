# carbon-calc

A browser-only calculator web app. Text goes in, gets parsed into a structured
form, runs through a calculator function, and is rendered back as text, HTML, or
a comparison between two entries.

See [`plan.md`](./plan.md) for the architecture and roadmap.

> Status: planning / scaffold. The calculator math and final output format are
> intentionally deferred — see the milestones in `plan.md`.

## Prerequisites

- [flox](https://flox.dev) — provides the development environment (Node toolchain).
  Everything else (Node, npm) comes from the flox environment, so flox is the only
  thing you install on your machine.

## Getting started

```sh
flox activate     # enter the dev environment (first run resolves the toolchain)
npm install       # install JS dependencies
npm run dev       # start the Vite dev server, then open the printed URL
```

`flox activate` reads [`.flox/env/manifest.toml`](./.flox/env/manifest.toml) and
drops you into a shell with the pinned Node toolchain. Run `exit` to leave it.

## Common commands

Run these from inside `flox activate`:

| Command           | What it does                                |
| ----------------- | ------------------------------------------- |
| `npm run dev`     | Dev server with hot reload                  |
| `npm run build`   | Production build to `dist/`                 |
| `npm run preview` | Serve the production build locally          |
| `npm test`        | Run unit tests                              |

## Project layout

```
src/
  main.ts          bootstrap + wire the UI to the pipeline
  ui/              DOM, inputs, mode + format selection
  core/            types, parser, pipeline, registry
  calculators/     pluggable calculator functions (placeholder for now)
  renderers/       text / html / comparison output
```

The pipeline is `text → parse → calculate → render`. New calculators and output
formats register themselves and need no changes to the pipeline or UI — see
`plan.md` for the interfaces.
