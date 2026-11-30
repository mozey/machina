# Agent Instructions

## Scope

- Do not create build artifacts (e.g. compiled binaries) at the repo root or
  anywhere outside `bin/`. Always write binaries to `bin/`; the repo root is
  for source and project files only.

## Project docs to keep current

- `README.md` contains a list of **workflows that differ from standard Wails
  (Node/npm) workflows** (this repo uses Deno + Vite). When the project adds,
  removes, or changes a workflow, update that README list in the same change.
