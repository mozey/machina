# Hide non-essential keys on the on-screen keyboard

Status: draft
Created: 2026-12-13

## Context

The on-screen keyboard (`frontend/src/lib/keyboard/Keyboard.svelte`) currently renders the full ANSI layout from `frontend/src/lib/keyboard/layout.ts`. The user wants to hide every key except letters, digits, the spacebar, both shifts, backspace, and enter. Rationale: the location of special/punctuation characters differs a lot between logical layouts (even across QWERTY variants) and the exact layout cannot be detected, so showing those keys teaches the wrong positions. The keys remain pressable and those characters still occur in lessons — they are simply not drawn.

Relevant files: `frontend/src/lib/keyboard/layout.ts` (ANSI data — add the visibility predicate here), `frontend/src/lib/keyboard/layout.test.ts` (extend), `frontend/src/lib/keyboard/Keyboard.svelte` (filter rendered keys), `frontend/src/lib/keyboard/geometry.ts` (`layoutPositions` — unchanged, filtering happens on its result), `frontend/src/lib/keyboard/fingers.ts` (unchanged — finger/zone derivation is independent of visibility), `frontend/src/lib/keyboard/chars.ts` (unchanged — punctuation still maps to keys for the finger hint).

### Design decisions

- **Hide in place: keys keep their exact unit-grid positions; hidden keys leave gaps.** The stagger, key widths, and row structure are untouched, so the keyboard silhouette stays exactly as it is today and each visible key stays at its physical position — which is what the finger-zone teaching relies on. Rejected: re-flowing rows to close the gaps (e.g. starting the QWERTY row at Q) — that moves keys away from their physical locations, contradicting "keep the keyboard the same", and would make the on-screen zones disagree with the stagger the user has learned.
- **Visibility is a pure predicate in `layout.ts`** (`isKeyVisible(code)`), matching the established convention that pure data/helpers live in framework-free modules covered by `deno task test` (`layout.ts`, `geometry.ts`, `fingers.ts`, `hands.ts`); the Svelte component only renders what they derive. The visible set is defined by key-code prefixes (`Key`, `Digit`) plus an explicit extra list (`Space`, `ShiftLeft`, `ShiftRight`, `Backspace`, `Enter`) — concise and stable; the tests pin the exact behavior either way.
- **Zone highlight and finger label need no changes.** `fingers.ts` derives zones from fingers, not from rendered keys; hidden keys are simply not rendered, so a zone class can never appear on them. When the next character is punctuation (e.g. `;`), the finger label and the zone highlight on that finger's *visible* keys (for the right pinky: `P`, `0`, `Enter`, `Backspace`) still guide the user — exactly the behavior the user wants, since the punctuation key itself is the one whose position we cannot trust.
- **`maxWidth` is computed from the filtered rows** (it already derives from `rows` in `Keyboard.svelte`), so the SVG hugs the visible keys instead of leaving an empty band on the right where the space row's modifiers were. The whole SVG narrows and scales up slightly inside the fixed window via the existing `max-width: 100%`; hands stay flanking the keyboard block because all hand coordinates derive from the same `keyboardX`/`maxWidth`.
- **Pressed-key feedback on hidden keys disappears naturally** — a hidden key has no rect to highlight. Physical presses still reach the exercise engine (which works on `event.key`, not on the keyboard component), so typing punctuation/Tab etc. keeps working unchanged.
- **No new dependencies; no Go/backend changes; no README workflow changes** (this feature adds no new dev workflow). `App.svelte`, `MethodPicker`, and the wireframe hands are untouched.

## Constraints

- Svelte 5 runes style (`$props`, `$derived`); pure modules stay framework-free and are covered by `deno task test`.
- The ANSI layout data itself (`ANSI.rows`, widths, stagger) must not change — visibility is a render-time filter, not a data change. `layout.test.ts`'s "every row is 15 key units wide" must keep passing.
- Hidden keys must remain fully functional at the app level: pressing them still types into the exercise, and the finger label/zone hint for punctuation characters still appears (on the visible keys of the assigned finger).
- Browser mode (`deno task dev`, no Wails runtime) must keep working — this feature is pure frontend.
- Do not modify `geometry.ts`, `fingers.ts`, `chars.ts`, `hands.ts`, or the hands/zone/label rendering.

## Plan

- [ ] Step 1 — Red: add failing tests for `isKeyVisible` to `frontend/src/lib/keyboard/layout.test.ts` (import it from `./layout.ts`). Cases: every `KeyA`–`KeyZ` is visible; every `Digit0`–`Digit9` is visible; `Space`, `ShiftLeft`, `ShiftRight`, `Backspace`, `Enter` are visible; the exact hidden set `Backquote Minus Equal Tab BracketLeft BracketRight Backslash CapsLock Semicolon Quote Comma Period Slash ControlLeft MetaLeft AltLeft AltRight MetaRight ContextMenu ControlRight` is not visible; and a partition test — every code in `ANSI.rows` is either visible or in that hidden list (guards against typos and future keys defaulting the wrong way). Run `cd frontend && deno task test` and confirm the new tests fail because `isKeyVisible` does not exist yet.
- [ ] Step 2 — Green: implement in `frontend/src/lib/keyboard/layout.ts` a module-level `const VISIBLE_EXTRA_CODES: ReadonlySet<string> = new Set(["Space", "ShiftLeft", "ShiftRight", "Backspace", "Enter"])` and `export function isKeyVisible(code: string): boolean { return code.startsWith("Key") || code.startsWith("Digit") || VISIBLE_EXTRA_CODES.has(code); }`, with a short doc comment explaining the rationale (punctuation/symbol positions vary per logical layout and cannot be detected, so those keys are not shown; they remain pressable and their characters still occur in lessons). Run `cd frontend && deno task test`; all tests pass, including the pre-existing layout tests.
- [ ] Step 3 — `frontend/src/lib/keyboard/Keyboard.svelte`: filter the rendered positions where `rows` is computed — `const rows = layoutPositions(ANSI).map((row) => row.filter((pos) => isKeyVisible(pos.key.code)));` (import `isKeyVisible` alongside `ANSI`). Nothing else changes: `maxWidth`, the hand placement, the viewBox, and the `{#each}` loops already derive from `rows`, so hidden keys simply vanish, leaving gaps at their physical positions. Run `cd frontend && deno task test` and `cd frontend && deno task build`; both pass.
- [ ] Step 4 — Manual verification per the Validation section; if the narrowed SVG makes the keys or hands look wrong in the fixed-size window, adjust `UNIT` or the hand area rather than reintroducing hidden keys.

## Validation

```sh
cd frontend && deno task test
```

All unit tests pass, including the new `isKeyVisible` cases in `layout.test.ts` and the untouched pre-existing suites.

```sh
cd frontend && deno task build
```

Build succeeds (catches Svelte template/type errors in `Keyboard.svelte`).

```sh
wails3 task dev
```

Manual checks in the app window:

1. The keyboard shows only letters, digits, the spacebar, both shifts, backspace, and enter; hidden keys leave gaps but every visible key sits exactly where it did before (stagger and silhouette unchanged).
2. Type through a lesson: pressed-key yellow, zone highlight, finger label, and hand highlight all behave as before for letters, digits, and space.
3. Type a lesson containing punctuation (e.g. a comma or period): the character is accepted by the exercise, the finger label appears, and the zone highlight shows on the *visible* keys of that finger — the punctuation key itself is not drawn.
4. Press hidden keys (Tab, CapsLock, `;`, Ctrl, …): the exercise responds to the characters they produce (where applicable) and nothing breaks; no highlight attempt is visible for them.
5. Toggle Regular/Alternative/Mozey: zone highlights update on the visible keys as before.
6. No clipping or scrollbars in the fixed-size window; hands still flank the keyboard without crowding; `cd frontend && deno task dev` in a plain browser renders the same reduced keyboard.

## Deviations & notes

(The implementing agent appends here: what changed relative to the plan and why. Empty at planning time.)
