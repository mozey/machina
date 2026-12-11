# Finger position display (regular / alternative)

Status: done
Created: 2026-12-11

## Context

Machina is inspired by the Stamina typing tutor, specifically its [alternative finger positioning](https://typingsoft.com/typing.htm): instead of resting on `ASDF`/`JKL;`, the fingers rest on `SDFV`/`NJKL`, which keeps the hands at a more natural angle (index fingers one key lower, on `V` and `N`). The user wants this visible while lessons are in progress: a plain-text hint naming the finger for the next character, a zone highlight of that finger's keys on the on-screen keyboard, a toggle between regular and alternative positioning, and an info modal explaining the selected method.

Reference material: the two Stamina work-zone diagrams (`asdf_large.gif` = traditional, `sdfv_large.gif` = alternative) were extracted during planning and are archived in `_excluded/2026-08 Alternative finger positioning/`. Per project `AGENTS.md`, `_excluded` is off-limits unless explicitly referenced — the tables below are the source of truth, so the implementer does not need to read them.

Relevant files: `frontend/src/lib/keyboard/layout.ts` (ANSI layout, `Finger` type, per-key traditional finger), `frontend/src/lib/keyboard/Keyboard.svelte` (SVG keyboard, pressed-key highlight), `frontend/src/lib/exercise/Exercise.svelte` (knows the next character via `snapshot`), `frontend/src/App.svelte` (renders `Exercise` and `Keyboard` as siblings; owns settings restore/persist), `frontend/src/lib/exercise/persist.ts` and `db.go` (generic key/value `settings` table — no schema change needed).

### Design decisions

- **Zone data lives in pure, framework-free modules** under `frontend/src/lib/keyboard/`, testable with `deno task test` like the rest of the codebase. `Keyboard.svelte` only renders what the pure helpers derive.
- **Traditional zones** come from the existing `finger` field in `layout.ts` (classic mapping). Rejected: adopting Stamina's traditional diagram number-row mapping (2=pinky, 3=ring, 4=middle, 5 6=left-index, 7 8=right-index, 9=right-middle, 0=right-ring — the physical-reach mapping, which differs from the classic one `layout.ts` encodes). Keeping the existing classic data avoids changing established behavior for a digits-only divergence; can be revisited later.
- **Alternative zones** are a new explicit per-key override table (below). It was derived from the Stamina alternative diagram plus ergonomic reasoning. The diagram's bands are geometric strips, not exact per-key assignments; two judgment calls were made and reviewed during brainstorming (uncorrected by the user): `Digit6` goes to the left index (straight up from its home `V`) rather than the left middle, and `KeyM` goes to the right index (below-right of its home `N`) rather than the right ring.
- **The finger hint describes the character key only.** For shifted characters (e.g. `A`) the hint names the finger of the letter key (`KeyA` → left pinky); the opposite-hand Shift press is not called out. Rejected: also naming the Shift finger — scope creep for marginal benefit; a possible follow-up.
- **Method selection is persisted** in the existing settings store (`finger_method`), matching the app's remember-UI-state convention (`page`, `lesson_id`).
- **No per-keystroke wiring inside the keyboard**: `Keyboard.svelte` stays a dumb renderer that receives `nextChar` and `method`; the zone is derived purely from those.

### Alternative finger table (override over `layout.ts`)

Home keys: left `S D F V` (pinky, ring, middle, index), right `N J K L` (index, middle, ring, pinky). Thumbs unchanged (`Space`/`AltRight` = `RT`, `AltLeft` = `LT`). Only these keys change from the traditional assignment:

| Finger | Keys (`KeyboardEvent.code`) |
| --- | --- |
| LP | `Digit1`, `Digit2`, `KeyW`, `KeyS` |
| LR | `Digit3`, `KeyE`, `KeyD` |
| LM | `Digit4`, `Digit5`, `KeyR`, `KeyT`, `KeyF`, `KeyG` |
| LI | `Digit6`, `KeyV`, `KeyB` |
| RM | `Digit7`, `KeyY`, `KeyU`, `KeyH`, `KeyJ` |
| RR | `KeyI`, `KeyK`, `Comma` |
| RP | `KeyO`, `KeyL` |

Everything else keeps its `layout.ts` finger. Full alternative zones for reference (traditional in parentheses where unchanged): LP = `` ` 1 2 `` Tab Q W Caps A S Z Shift; LR = 3 E D X; LM = 4 5 R T F G C; LI = 6 V B; RI = N M; RM = 7 8 Y U H J; RR = 9 I K ,; RP = 0 - = O P [ ] \ L ; ' Enter . / ShiftRight MetaRight ContextMenu ControlRight.

## Constraints

- No new dependencies; styling uses the existing Tailwind + daisyUI plugins.
- Svelte 5 runes style matching the codebase (`$props`, `$state`, `$derived`, `$effect`); pure modules stay framework-free.
- Browser mode (`deno task dev`, no Wails runtime) must keep working: persistence calls are guarded by the `backend`/`restored` gates exactly like the existing settings effect in `App.svelte`.
- The window is fixed-size (1100×720, sized to fit lesson + keyboard without scrolling). The new finger-label line and control row under the keyboard must not cause clipping or scrollbars — keep them compact (`text-sm`, small buttons) and verify visually.
- The pressed-key highlight (yellow, `.key.active`) must remain visually dominant over the new zone highlight.
- Do not modify the Go backend: the settings table is generic key/value and `AppService.GetSettings`/`SetSetting` already exist.

## Plan

- [x] Step 1 — Red: create `frontend/src/lib/keyboard/chars.test.ts` and `frontend/src/lib/keyboard/fingers.test.ts` with failing tests. `chars.test.ts` covers `charToKey`: lowercase/uppercase letters (`a` → `{ code: "KeyA", shift: false }`, `A` → `{ code: "KeyA", shift: true }`), digits (`5` → `Digit5`), every shifted symbol row (`` ` ~ - = [ ] \ ; ' , . / `` and `! @ # $ % ^ & * ( ) _ + { } | : " < > ?`), `space` → `{ code: "Space", shift: false }`, `\n` → `{ code: "Enter", shift: false }`, and unknown characters (`é`, `\t`, `“`) → `null`. `fingers.test.ts` covers: alternative home keys (`S`→LP, `D`→LR, `F`→LM, `V`→LI, `N`→RI, `J`→RM, `K`→RR, `L`→RP via `fingerForCode` with method `"alternative"`); traditional mapping unchanged (`S`→LR, `F`→LI, `J`→RI with `"regular"`); exhaustiveness — every key code in `ANSI` resolves to a finger under both methods; and `zoneCodesForChar`: e.g. `"q"` under `"alternative"` returns a set containing `KeyW`, `Digit2`, `KeyS`, `KeyA` and NOT `KeyE`; `"j"` under `"regular"` returns a set containing `KeyN`, `KeyY` (right-index zone) but under `"alternative"` returns a set containing `KeyY`, `KeyU`, `KeyH` and NOT `KeyN`; `"A"` (shifted) resolves through `KeyA` to the LP zone in both methods; an unmappable char returns `null`/empty.
- [x] Step 2 — Green: create `frontend/src/lib/keyboard/chars.ts` (`charToKey(char: string): { code: string; shift: boolean } | null`) and `frontend/src/lib/keyboard/fingers.ts` (`type FingerMethod = "regular" | "alternative"`, the alternative override table from the Context section, `fingerForCode(code: string, method: FingerMethod): Finger`, `zoneCodesForChar(char: string, method: FingerMethod): readonly string[] | null` — null when `charToKey` fails, and `FINGER_LABELS: Record<Finger, string>` mapping e.g. `LP` → `"Left pinky"`, `RT` → `"Right thumb"`). Run the tests; all pass.
- [x] Step 3 — `frontend/src/lib/keyboard/Keyboard.svelte`: add props `nextChar: string | null = null` and `method: FingerMethod = "regular"`; derive `zone = zoneCodesForChar(nextChar ?? "", method)`; add a `zone` class to keys whose code is in that set, styled as a slightly lighter grey fill (e.g. `#52525b`) that the existing `.key.active` yellow overrides (order the `.key.zone.active` rule after `.key.zone` or use specificity); render a compact line below the SVG — `<p class="text-sm text-base-content/70">{FINGER_LABELS[finger]}</p>` — shown only when `nextChar` maps to a key (hidden when `nextChar` is null or unmappable). Verify in `deno task dev` browser mode by temporarily passing a prop.
- [x] Step 4 — `frontend/src/lib/exercise/Exercise.svelte`: add optional prop `onNextCharChange?: (char: string | null) => void`; add an `$effect` that calls it with `snapshot.target[snapshot.index]` while the phase is not `"finished"` (index within bounds) and `null` when finished or out of bounds, so it fires on every keystroke, restart, and lesson change.
- [x] Step 5 — Create `frontend/src/lib/keyboard/MethodPicker.svelte`: props `method: FingerMethod` and `onToggle: (m: FingerMethod) => void`; renders a daisyUI `join` with two small buttons (`Regular` / `Alternative`, active one highlighted) plus a `?` icon button (`btn btn-circle btn-ghost btn-xs`, aria-label "About finger positioning") that opens a daisyUI modal (`dialog.showModal()`). Modal content per method: regular — standard touch typing, home row `A S D F` / `J K L ;`, each finger works its column; alternative — Stamina-style positioning, home keys `S D F V` / `N J K L`, index fingers rest one key lower for a more natural hand angle, with attribution "Based on the alternative finger positioning of the Stamina typing tutor by Alexey Kazantsev (typingsoft.com/typing.htm)".
- [x] Step 6 — `frontend/src/App.svelte`: add `let fingerMethod = $state<FingerMethod>("regular")`; restore it in `onMount` from `settings["finger_method"]` (accept only `"regular" | "alternative"`, default `"regular"`); persist it by adding `void backend.AppService.SetSetting("finger_method", fingerMethod).catch(() => {});` to the existing settings `$effect`; in the tutor branch render `<Exercise ... onNextCharChange={(c) => (nextChar = c)} />`, then `<Keyboard nextChar={nextChar} method={fingerMethod} />` followed by `<MethodPicker method={fingerMethod} onToggle={(m) => (fingerMethod = m)} />` (with `let nextChar = $state<string | null>(null)`), laid out so the picker row sits directly under the keyboard without growing the layout.
- [x] Step 7 — Manual verification per the Validation section; fix any layout clipping in the fixed-size window. (Verified by the user in the app on 2026-12-11, after the window-size/layout fixes recorded in Deviations & notes.)

## Validation

```sh
cd frontend && deno task test
```

All unit tests pass, including the new `chars.test.ts` and `fingers.test.ts`.

```sh
wails3 task dev
```

Manual checks in the app window:

1. Tutor page shows the keyboard; before typing, no finger label and no zone highlight.
2. Type a few characters: the label under the keyboard names the finger of the next character (e.g. lesson 1 `df jk` → "Left middle" for `d`, then "Left index" for `f`), and that finger's keys render in lighter grey; the pressed key still flashes yellow.
3. Type an uppercase or symbol character: the label reflects the character key's finger.
4. Finish a lesson: the label and zone highlight disappear.
5. Toggle Alternative: the zone for the same next character changes (e.g. for `j` the highlighted zone moves from `Y U H J N M 7` to `7 8 Y U H J`), and the label updates accordingly.
6. Click `?`: the modal opens showing info for the selected method; Escape or backdrop click closes it.
7. Switch to Alternative, quit the app, relaunch: the toggle is still on Alternative (persisted setting).
8. `cd frontend && deno task dev` in a plain browser: toggle and modal work, zone highlight works, no persistence errors in the console (backend absent).

## Deviations & notes

- Step 4 vs Validation check 1 conflict: Step 4 reports the next char from the `ready` phase (hint visible before typing); Validation check 1 expected no hint before typing. Initially resolved in favor of check 1 (gate on `running`), but the user confirmed they want the pre-typing hint — and the running-gate caused a layout jump when the label appeared on the first keystroke. Final resolution: gate on `phase !== "finished"` (Step 4's literal wording), and the label line in `Keyboard.svelte` is always rendered with reserved height (`h-5`) so showing/hiding content never shifts the centered layout. Validation check 1 is superseded by user decision.
- Layout fix for the fixed-size window: the finished-state stats + Restart button were clipped by the exercise card (`overflow-hidden`) once the label line + picker row were added under the keyboard (the card shrank below the ~310px the finished UI needs). First fixed by moving the label + picker into a side column beside the keyboard; the user rejected the side placement, so the final fix — per their request — enlarges the window from 1100×720 to 1100×780 (`main.go`) and restores the label + picker stacked under the keyboard. Measured via a CDP-driven headless-Chrome session at the real viewport height: Restart button unclipped with ~28px slack, label/picker under the keyboard with ~32px viewport slack. This supersedes the plan's 1100×720 constraint ("sized to fit without scrolling" still holds).
- Step 7 manual GUI verification is pending — automated checks (`deno task test`, `deno task build`) pass, but the in-app checks need a human at the window.
- Bug found during verification: `charToKey("")` returned `{ code: "Key" }` instead of null (`"abc".includes("")` is true), so `Keyboard.svelte`'s `nextChar ?? ""` derived crashed with `unknown key code: Key` on mount, leaving a blank screen. Fixed with a single-character guard in `chars.ts` plus a regression test; verified the app renders in headless Chrome against `deno task dev`.
