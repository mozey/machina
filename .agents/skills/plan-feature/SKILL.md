---
name: plan-feature
description: Write a structured implementation plan for a feature as a markdown file in spec/, designed to be handed off to and executed by a different agent session or model. Use when the user asks to plan, spec, or design a feature before implementing it.
---

# Plan a Feature

Produce an implementation plan as a markdown file in `spec/`. The plan will be
executed later by a different agent session, possibly a different model, with
no access to this conversation. The plan file must therefore be fully
self-contained.

## Process

1. **Gather context first.** Read the relevant source files, `ARCHITECTURE.md`,
   and any existing plans in `spec/` that touch the same area — including
   completed plans in `spec/done/`, which record decisions already shipped.
   Do not write a plan based on assumptions about code you haven't read.
2. **Ask before guessing.** If requirements are ambiguous (scope, edge cases,
   API shape), ask the user targeted questions before writing the plan.
3. **Write the plan file** to `spec/yyyy-mm-dd-feature-description.md`, using
   today's date and a short kebab-case description
   (e.g. `spec/2026-08-13-add-payment-webhooks.md`). Follow the structure in
   `templates/plan.md`.
4. **Do not implement.** This skill produces a plan only. Stop after writing
   the file and summarizing it for the user, unless they explicitly ask you to
   proceed with implementation.

## Writing steps that hand off well

The implementing agent should never have to re-derive your reasoning:

- Every step names the actual files to create or change, by project-relative
  path.
- Every step has a verifiable outcome (a behavior, a passing command, a
  visible artifact) — not "improve X" but "X does Y when Z".
- Steps are ordered so the project builds/passes tests after each one where
  practical.
- Keep steps small enough that one can be completed and verified in a single
  sitting; split anything larger.
- Record decisions *and* rejected alternatives in the Context section when the
  choice is non-obvious, so the implementer doesn't relitigate them.
- List exact commands in the Validation section; the implementer will run them
  verbatim.

## After writing the plan

- Set `Status: draft` in the file.
- Tell the user the plan is ready for review, and remind them the handoff
  prompt for a fresh thread is simply:
  "Implement the plan in @spec/<filename>.md"
