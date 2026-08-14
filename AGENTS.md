# Agent Instructions

## Scope

- Ignore the contents of the `_excluded` directory unless it is specifically
  mentioned in the request. Do not read, search, or modify files under
  `_excluded` unless instructed to.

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
