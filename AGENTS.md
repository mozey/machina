# Agent Instructions

## Scope

- Do not create build artifacts (e.g. compiled binaries) at the repo root or
  anywhere outside `bin/`. Always write binaries to `bin/`; the repo root is
  for source and project files only.

## Project docs to keep current

- `ARCHITECTURE.md` contains a list of **workflows that differ from standard
  Wails (Node/npm) workflows** (this repo uses Deno + Vite). When the project
  adds, removes, or changes a workflow, update that ARCHITECTURE.md list in the
  same change.

## No local paths in versioned docs

- Never write machine-specific absolute paths (e.g. `/Users/mozey/...`) to any
  file that is versioned (docs, specs, comments, configs). Use environment
  variables or portable references instead, e.g. `$HOME`, `$GOPATH`,
  `$GOCACHE`, `$PRO_PATH`.
