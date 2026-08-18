# Ignore modifier-key keypresses in the exercise

Status: done
Created: 2026-08-18

## Context

The typing tutor captures keypresses to drive the exercise. The capture lives in
`machina/frontend/src/lib/exercise/Exercise.svelte`, which binds `keydown` on
`window` and, for every handled `insert`/`backspace` action, calls
`event.preventDefault()` (see `onKeyDown`, L24-36):

```ts
function onKeyDown(event: KeyboardEvent) {
  const action = keyEventToAction(event.key, event.repeat);
  if (action.type === "insert") {
    exercise.insert(action.char);
    event.preventDefault(); // ← swallows shortcuts
    refresh();
  } else if (action.type === "backspace") {
    exercise.backspace();
    event.preventDefault(); // ← swallows shortcuts
    refresh();
  }
}
```

`keyEventToAction` (`machina/frontend/src/lib/exercise/input.ts`) only inspects
`event.key` and `event.repeat`. It ignores the modifier keys (`ctrlKey`,
`metaKey`, `altKey`), so a shortcut chord like `Cmd+C` arrives as `key === "c"`
and is treated as a plain `insert`, which then calls `preventDefault()` and
blocks the native copy. The same happens for `Cmd+V` and the DevTools
accelerator `Option+Cmd+I` (`key === "i"`).

This feature fixes the capture so that **any keypress with a shortcut modifier
held is ignored by the exercise**: no `insert`/`backspace`, and critically no
`preventDefault()`. Shortcuts keep working while the lesson stays "hot" — the
user does not need to click to activate/deactivate the tutor, and there is no
visual active/inactive indicator.

### What this does and does not fix

- **Fixes (app focused):** menu accelerators such as `Option+Cmd+I` (Open
  Developer Tools) and app-level `Cmd+C` / `Cmd+V` / `Cmd+X` now reach the OS /
  webview because the exercise no longer calls `preventDefault()` when a
  modifier is held.
- **Does not fix (DevTools focused):** copy/paste *inside* the DevTools panel.
  When the DevTools window has focus, the app's `window` `keydown` listener does
  not fire at all, so no app code — including this change — can affect it. That
  behaviour is governed by DevTools/window focus and is out of scope.

### Key decisions and rejected alternatives

- **Modifier guard in the input mapping, not in the handler (chosen).**
  `keyEventToAction` is the single pure, framework-agnostic function that turns
  a key event into an exercise action and is already unit-tested in
  `frontend/src/lib/exercise/input.test.ts`. Putting the guard there keeps the
  logic testable under `deno test` and keeps `Exercise.svelte` a thin view.
  Rejected: adding the check inline in `Exercise.svelte`'s `onKeyDown` would
  leave untestable branch logic in the component.

- **Pass the three modifier booleans explicitly (chosen).** The mapping takes
  `key`, `repeat`, and a new `modifiers` argument `{ ctrl, meta, alt }`. It stays
  decoupled from `KeyboardEvent`/DOM types, so it remains pure and testable.
  Rejected: passing the whole `KeyboardEvent` couples a pure module to DOM
  types and breaks the existing string/boolean test calls.

- **Guard on `ctrl` OR `meta` OR `alt`, not on `shift` (chosen).** `shift` must
  NOT be blocked: `event.key` already reflects Shift (e.g. `"A"` vs `"a"`), and
  the exercise deliberately relies on that for uppercase characters. The three
  guarded modifiers cover the macOS shortcut keys (`meta` = Cmd, `alt` =
  Option) and the Windows/Linux shortcut keys (`ctrl` = Ctrl, `alt` = Alt).
  Rejected: also guarding `shift` would break uppercase input.

- **Default the `modifiers` argument to "no modifiers held" (chosen).** This
  keeps the existing seven test call sites (e.g. `keyEventToAction("a", false)`)
  valid without edits, and makes the added modifier logic additive.
  Rejected: making `modifiers` required would force churn across every existing
  test for no benefit.

### Note on AltGr

On some Windows/Linux layouts, `AltGr` is reported as `ctrlKey + altKey`, which
this guard will treat as a shortcut and ignore. This is acceptable for v1: the
demo lesson is plain ASCII and `AltGr` is not needed to type it. If a future
lesson requires `AltGr`-composed characters, revisit the guard (and note that
the exercise's broader input layer is already flagged for a textarea/beforeinput
rework in `spec/done/2026-08-15-typing-exercises.md`).

## Constraints

- Svelte 5 / TypeScript, Deno + Vite (no Node/npm). See
  `machina/ARCHITECTURE.md`.
- `input.ts` must remain a pure, framework-agnostic module that unit-tests under
  `deno test`; do not import DOM or Svelte types into it.
- Do not change the `insert`/`backspace`/`ignore` action semantics for non-modifier
  keypresses. Lowercase/uppercase letters, space, digits, `Backspace`, and
  `repeat` must behave exactly as today.
- Do not change the Go backend, `appservice.go`, `db.go`, or regenerate
  bindings. This is frontend-only.
- Do not modify `Keyboard.svelte`. It highlights physical keys and never calls
  `preventDefault()`, so it does not block shortcuts and needs no change.
- Do not add a click-to-activate toggle or a visual active/inactive indicator;
  the lesson stays always-hot.

## Plan

- [x] Step 1 — Add a `ModifierKeys` type and extend `keyEventToAction` in
  `machina/frontend/src/lib/exercise/input.ts`.

  Add an exported interface and an optional third parameter, defaulting to "no
  modifiers held":

  ```ts
  export interface ModifierKeys {
    ctrl: boolean;
    meta: boolean;
    alt: boolean;
  }

  export function keyEventToAction(
    key: string,
    repeat: boolean,
    modifiers: ModifierKeys = { ctrl: false, meta: false, alt: false },
  ): InputAction {
    if (modifiers.ctrl || modifiers.meta || modifiers.alt) {
      return { type: "ignore" };
    }
    if (repeat) return { type: "ignore" };
    if (key === "Backspace") return { type: "backspace" };
    if (key.length === 1) return { type: "insert", char: key };
    return { type: "ignore" };
  }
  ```

  Verifiable outcome: `input.ts` compiles; the existing seven tests in
  `input.test.ts` still pass unchanged because the new argument defaults.

- [x] Step 2 — Add tests for the modifier guard in
  `machina/frontend/src/lib/exercise/input.test.ts`.

  Add `Deno.test` cases covering, for each of the three modifiers held (and one
  case with multiple modifiers held), that a single printable character is
  mapped to `{ type: "ignore" }` rather than `insert`. Use `"a"` as the sample
  key. Also assert that `shift` is *not* part of the guard by confirming an
  uppercase key already reaches `insert` via the existing uppercase test (no new
  code needed for that — just do not add a shift branch).

  Example additions:

  ```ts
  Deno.test("Ctrl held maps printable to ignore", () => {
    assertEquals(
      keyEventToAction("a", false, { ctrl: true, meta: false, alt: false }),
      { type: "ignore" },
    );
  });
  // ...and equivalents for meta, alt, and a combined ctrl+meta+alt case.
  ```

  Verifiable outcome: `deno task test` reports the new modifier cases passing,
  and all pre-existing cases still pass.

- [x] Step 3 — Pass the modifiers from the handler in
  `machina/frontend/src/lib/exercise/Exercise.svelte`.

  In `onKeyDown`, change the `keyEventToAction` call to pass the event's
  modifier state:

  ```ts
  const action = keyEventToAction(event.key, event.repeat, {
    ctrl: event.ctrlKey,
    meta: event.metaKey,
    alt: event.altKey,
  });
  ```

  Leave the rest of `onKeyDown` unchanged. Because a modifier chord now maps to
  `ignore`, the `insert`/`backspace` branches (and their `preventDefault()`
  calls) no longer run for those chords.

  Verifiable outcome: `Exercise.svelte` compiles; typing plain characters and
  `Backspace` still advances/reverts the exercise exactly as before.

## Validation

```sh
# from $PRO_PATH/machina/frontend
deno task test
```

Expected: all tests pass, including the existing `input.test.ts` cases and the
new modifier-guard cases (no other tests affected).

```sh
# from $PRO_PATH/machina/frontend
deno task build
```

Expected: Vite production build completes without errors (validates
`input.ts` and `Exercise.svelte` compile).

```sh
# from $PRO_PATH/machina
wails3 task dev
```

Expected: the native window opens and the lesson behaves normally.

Manual checks:

- Typing the demo lesson still advances the cursor and highlights correct/incorrect
  characters; `Backspace` still reverts; uppercase characters (Shift held) still
  insert correctly.
- With the app window focused, `Option+Cmd+I` (macOS) opens Developer Tools
  instead of inserting a character into the lesson.
- With the app window focused, `Cmd+C` / `Cmd+V` / `Cmd+X` behave as native
  shortcuts and do not insert characters.
- `Ctrl` (Windows/Linux) and `Alt`-based shortcuts are likewise ignored by the
  exercise (no character inserted, no `preventDefault`).

## Deviations & notes

(The implementing agent appends here: what changed relative to the plan and
why. Empty at planning time.)
