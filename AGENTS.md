# Agent Instructions

## Scope

- Ignore the contents of the `_excluded` directory unless it is specifically
  mentioned in the request. Do not read, search, or modify files under
  `_excluded` unless instructed to.
- Stay within the project directory (`$PRO_PATH/machina`). Do not read,
  search, or modify files outside it (including the Go module cache,
  `$GOPATH/pkg/mod`, and other Go toolchain caches) unless the user explicitly
  asks. Prefer re-running generators inside the project over inspecting
  toolchain internals.
- `$PRO_PATH` is an environment variable that points to the user's projects
  directory (the parent of this project). Use `$PRO_PATH/machina` to refer to
  this project in commands and docs rather than an absolute path on the user's
  machine.
- Do not create build artifacts (e.g. compiled binaries) at the repo root or
  anywhere outside `bin/`. Always write binaries to `bin/`; the repo root is
  for source and project files only.

## Git

- Do not stage files or create git commits. The user handles `git add` and
  committing manually.
- Git metadata writes (including `git add`, `git commit`, and `git mv`) may be
  blocked by the sandbox. When one is needed, request it through the `terminal`
  tool with `unsandboxed: true` and a short `reason`, so Zed prompts the user to
  approve and run it — do not leave the user to copy-paste the command, and do
  not work around the sandbox by relocating files/caches into the project.

## Implementation plans

Implementation plans live in `spec/`, one markdown file per feature, named
`yyyy-mm-dd-feature-description.md` (e.g. `spec/2026-08-13-add-payment-webhooks.md`).
The date is the day the plan was created. Completed plans are moved to
`spec/done/`; the plan's `Status` line is the source of truth for its state.

### When writing a plan

- Use the `plan-feature` skill.
- Write the plan file; do not implement anything in the same session unless
  explicitly asked.

### When implementing a plan

- Read the referenced plan file in `spec/` before touching any code. The plan
  is the contract: follow its steps and constraints.
- Check off plan items (`- [ ]` → `- [x]`) in the plan file as you complete them.
- If you must deviate from the plan, stop and confirm with the user first, then
  record what changed and why under the plan's "Deviations & notes" section.
- Update the plan's `Status` line as work progresses
  (`draft` → `approved` → `in-progress` → `done`).
- Run the commands listed in the plan's "Validation" section before declaring
  a step or the overall plan complete.
- After setting `Status: done`, move the plan into `spec/done/` as the final
  step (`git mv spec/<file>.md spec/done/<file>.md`). Do not rename the file.

## Project docs to keep current

- `README.md` contains a list of **workflows that differ from standard Wails
  (Node/npm) workflows** (this repo uses Deno + Vite). When the project adds,
  removes, or changes a workflow, update that README list in the same change.
