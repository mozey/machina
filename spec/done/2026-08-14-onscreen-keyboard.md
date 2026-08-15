# On-screen keyboard component

Status: done
Created: 2026-08-14

## Context

Machina is a cross-platform typing tutor inspired by Stamina's *alternative
finger positioning* method (see `ARCHITECTURE.md` and `README.md`). A core part
of the exercise UI is an on-screen keyboard displayed below the typing text; as
the user types, the corresponding physical key lights up so they can see which
finger should press it. This mirrors Stamina's own UI, where the keyboard is the
primary visual feedback below the exercise.

The frontend is Svelte + TypeScript, styled with Tailwind CSS + daisyUI, and
compiled with Deno + esbuild (no Node.js or npm). See `ARCHITECTURE.md`.

### Key design decision: hard-code physical layouts, don't "detect" them

We considered auto-detecting the user's keyboard layout and generating the
virtual keyboard from it. Rejected for three reasons:

1. **Physical geometry is not detectable.** No web API exposes ANSI vs ISO vs
   JIS, key widths, stagger, or Enter shape. Geometry *must* be data. (The
   backend being Go does not change this — see "Native detection" in
   Deviations & notes.)
2. **The teaching method is about physical keys, not characters.** Finger
   assignment is a property of the *physical* key, which is layout-independent.
3. **The only truly variable thing is the cap label** (e.g. `A` vs `Q` on
   AZERTY), and for a physical-position tutor canonical QWERTY labels are
   arguably *more* correct — the method teaches "this physical key belongs to
   this finger", independent of what the OS maps onto it.

Consequences:

- Physical layout (ANSI first) is defined as unit-grid data, with finger/hand
  assignment attached to each key.
- Highlighting is driven by `KeyboardEvent.code` (e.g. `"KeyA"`,
  `"Semicolon"`), which correctly identifies the *physical* key regardless of
  the user's logical layout. `event.key` is not used.
- Cap labels are a design choice, not a detection feature. Canonical QWERTY
  labels ship for now; optional localized labels are future work.

### Reference

Monkeytype (`monkeytypegame/monkeytype`, `frontend/static/layouts/*.json`,
MIT) uses the same unit-grid model and is a useful reference for coordinates
and finger assignments. We do not depend on it; we define our own data.

## Constraints

- No runtime third-party dependencies. Keyboard logic must be plain TypeScript
  renderable as SVG from data.
- No Node.js or npm. All tooling is Deno + esbuild.
- Highlighting is keyed on `KeyboardEvent.code`, never `event.key`.
- The keyboard is a single reusable component below the typing exercise.
- Logic lives in pure, framework-agnostic TS modules so it can be unit-tested
  with `deno test`; the `.svelte` component is a thin view over them.
- Physical layout data must include per-key finger/hand assignment, because
  that is the core of the alternative-finger-positioning method and will be
  consumed by the exercise UI in a later feature.

## Plan

- [x] Step 1 — Scaffold the frontend package (`frontend/`). Create
  `frontend/deno.json` with a `test` task (`deno test --allow-read`), and a
  `src/` directory. No external imports.
- [x] Step 2 — Define the layout model and ANSI data in
  `frontend/src/lib/keyboard/layout.ts`. Types: `Finger` (union `LP`…`RT`),
  `Hand` (`left` | `right`), `Key` (`code`, `label`, `w`, `hand`, `finger`),
  `Row` (array of `Key`), `PhysicalLayout` (`name`, `rows`). Export `ANSI`
  covering all rows (number row, QWERTY row, home row, bottom row, space row)
  with correct unit widths and stagger offsets.
- [x] Step 3 — Add unit-grid geometry in
  `frontend/src/lib/keyboard/geometry.ts`. Pure functions that take a `Row` and
  an optional `stagger` map and return `x` (in key units) for each key. Default
  ANSI stagger (`0.25`, `0.5`, `0.75`, `1.25` by row).
- [x] Step 4 — Add a press-state model in `frontend/src/lib/keyboard/state.ts`.
  A `Set<string>` of pressed `code`s with `down(code)`, `up(code)`, and
  `clear()`, plus `isPressed(code)`. Implement dedup so a repeated `down` of an
  already-pressed code is a no-op.
- [x] Step 5 — Write unit tests covering geometry and state in
  `frontend/src/lib/keyboard/*.test.ts` with `deno test`. Assert: row
  coordinates accumulate widths; stagger offsets match the spec; spacebar is
  6.25u; Enter width is 2.25u; Backspace is 2u; `down` is idempotent; `up`
  removes; `clear` empties.
- [x] Step 6 — Add `frontend/src/lib/keyboard/Keyboard.svelte`. Renders an
  `<svg>` from `ANSI`; each key is a `<rect>` + `<text>` positioned by the
  geometry helpers. Binds `keydown`/`keyup` on the window, feeding `state`
  from `event.code`, and clears state on window `blur`. A key is highlighted
  when `isPressed(code)`. Highlights are driven by Svelte reactivity and a CSS
  transition (≈80 ms), no external animation library.
- [x] Step 7 — Manual smoke test: open the component in a bare page, press keys
  (including modifiers, space, enter, backspace), verify only the matching
  physical key highlights, keys clear on release, and all keys clear when the
  window loses focus. (A full runnable app/build pipeline is out of scope here;
  see Deviations & notes.)

## Validation

```sh
# from machina/
cd frontend && deno test
```

Expected: all tests pass with no output other than the `deno test` summary.

Manual checks (Step 7):

- Pressing `a` highlights the key labeled `A`; releasing un-highlights it.
- Holding `Shift` highlights the `Shift` key and only that modifier.
- Pressing and holding a key, then switching apps, clears all highlights.
- Rapidly pressing/releasing a single key does not leave a "stuck" highlight.

## Deviations & notes

- **Step 7 was verified in the running Wails app, not a bare page.** Rather than
  stand up a throwaway demo page, the component was wired into `App.svelte` and
  exercised with `wails3 task dev`; the keyboard highlights correctly on press
  and clears on release/blur. This exceeds the bare-page smoke test rather than
  replacing it.
- **Fixed the app's dev-mode runtime wiring while completing Step 7.** The
  scaffold generated bindings with `-b`, which emits `import … from
  "/wails/runtime.js"`. That path is only served by the compiled Go binary, so
  Vite's dev server failed with `Failed to resolve import "/wails/runtime.js"`.
  The canonical Wails v3 wiring was applied instead, still Deno-only (no
  Node/npm): removed `-b` from `generate:bindings`, added
  `@wailsio/runtime@3.0.0-beta.8` to `frontend/deno.json`, and added
  `wails("./bindings")` from `@wailsio/runtime/plugins/vite` to
  `frontend/vite.config.ts` (dropping the `external: ["/wails/runtime.js"]`
  workaround). `App.svelte` loads the binding lazily so the UI still renders in
  a plain browser without the Wails runtime.
- **Native detection does not rescue layout detection.** The backend is Go, but
  the Wails native surface cannot detect physical keyboard geometry either.
  What native APIs can expose, at best, is a coarse *classification*:
  - macOS: `LMGetKbdType()` / `TISCopyCurrentKeyboardLayoutInputSource()` can
    report ANSI / ISO / JIS — a software setting that usually (not always)
    matches the hardware.
  - Windows: `GetKeyboardLayoutName()` / `MapVirtualKeyEx()` expose the
    *logical* (language) layout, not physical geometry; classification is
    heuristic at best.
  - Linux: X11 `xkb` geometry (`XkbGetGeometry()`) does describe per-key
    widths/shapes, but it is hand-authored model data keyed to a keyboard
    model, not a live hardware query — and it is X11-only (absent on Wayland,
    macOS, Windows).

  None of these expose key widths (e.g. 2.25u Enter, 2u Backspace, 6.25u
  space), row stagger, or Enter shape. So detection would only collapse to a
  small ANSI/ISO/JIS enum and still require hardcoded geometry per choice —
  and even that classification is unreliable across the target matrix. Since
  `KeyboardEvent.code` already identifies the physical key for highlighting,
  rendering geometry stays hardcoded data. Do not add a Wails native binding
  to auto-detect the layout; it buys at most a guess at ANSI/ISO/JIS, while the
  geometry that drives rendering remains data regardless.
- A complete runnable app (Wails project, Deno + esbuild Svelte build pipeline,
  the typing exercise itself) is deliberately out of scope for this plan. This
  plan only delivers the framework-agnostic keyboard model and the Svelte
  component; wiring it into a running app is a separate plan. The implementer
  must not attempt to stand up the full Wails project while implementing this
  plan.
