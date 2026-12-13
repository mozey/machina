# Wireframe hands flanking the keyboard

Status: done
Created: 2026-12-12

## Context

The tutor already shows a text hint ("Left pinky", …) under the keyboard plus a work-zone highlight on the keys of the finger that types the next character (see `spec/done/2026-12-11-finger-position-display.md` for that feature and its data model). The user wants, in addition, two grey wireframe hands — one on each side of the on-screen keyboard — with the finger corresponding to the current character outlined in yellow, in the same style as the keyboard's zone highlight. The text hint stays.

Relevant files: `frontend/src/lib/keyboard/Keyboard.svelte` (single SVG rendering keys; owns `nextChar`/`method` props and the zone derivation), `frontend/src/lib/keyboard/fingers.ts` (`fingerForCode`, `zoneCodesForChar`, `FingerMethod`), `frontend/src/lib/keyboard/chars.ts` (`charToKey`), `frontend/src/lib/keyboard/layout.ts` (`Finger` union: `LP LR LM LI LT RT RI RM RR RP`), `frontend/src/lib/keyboard/hands.test.ts` (new), `frontend/src/App.svelte` (renders `Keyboard` — no changes expected).

### Design decisions

- **Hands render inside the same `Keyboard.svelte` SVG**, with the viewBox widened by a hand area on each side and the keyboard block shifted right by the left-hand area's width. One SVG means hands and keys scale together under the existing `max-width: 100%; height: auto` and can never misalign. Rejected: separate hand SVG components in a flex row — three independently scaling SVGs complicate the fixed-height window layout and can drift out of alignment.
- **Hand geometry lives in a new pure module `frontend/src/lib/keyboard/hands.ts`**, framework-free and unit-testable with `deno task test`, matching the established convention (`layout.ts`, `geometry.ts`, `fingers.ts` are pure data; the Svelte component only renders what they derive). It exports, per hand, an SVG path for the palm and one path per finger keyed by `Finger` code.
- **Wireframe style**: fingers and palm are unfilled shapes stroked in the same grey as idle key borders (`#52525b`), so the hands read as quiet wireframes against the dark background. The active finger gets `stroke: #fbbf24; stroke-width: 1.5` — exactly the `.key.zone` treatment — applied to the whole finger outline, not just the fingertip. Rejected: filling the active finger yellow; the user asked for a yellow border similar to the keyboard, and a fill would compete with the pressed-key highlight.
- **The highlighted finger is derived from the existing helpers**: `charToKey(nextChar)` → `fingerForCode(code, method)`, exposed as a new pure helper `fingerForChar(char, method): Finger | null` in `fingers.ts` (null when the character is unmappable or `nextChar` is null). This automatically respects the regular/alternative/mozey methods and needs no new state. Thumbs work for free: space maps to `RT`, so the right thumb highlights on space; `LT` still gets a path so every `Finger` code is renderable.
- **Hand shape is a stylized top-down wireframe**: palm outline plus five rounded fingers, fingers pointing toward the keyboard (left hand on the left, right hand mirrored on the right). This is a hint aid, not anatomy — simple rounded-rectangle fingers on a palm are enough; exact vertical alignment of fingers with keyboard rows is not required.
- **Sizing**: each hand area is ~3 key units wide plus a ~0.5u gap, widening the SVG from 15u to ~22u. At `UNIT = 48` that is ~1056px + padding; the SVG's `max-width: 100%` scales it down slightly inside the 1100×780 window's content box (~1036px), which is acceptable. If the scaled-down keys look too small in manual verification, reduce `UNIT` or the hand width rather than growing the window.
- **Accessibility**: the hand groups are decorative (`aria-hidden="true"`); the existing `aria-label` on the SVG and the `aria-live` finger label in `App.svelte` carry the information.
- **No new dependencies**; no Go/backend changes; the text finger label and `MethodPicker` stay as they are.

## Constraints

- Svelte 5 runes style (`$props`, `$derived`); pure modules stay framework-free and are covered by `deno task test`.
- The pressed-key yellow (`.key.active`) must remain visually dominant; the hand highlight uses the same yellow as `.key.zone` but never fills.
- The fixed-size window (1100×780) must not clip or scroll: the widened SVG fits via `max-width: 100%` scaling; verify the exercise card, finger label, and picker row still fit.
- Browser mode (`deno task dev`, no Wails runtime) must keep working — this feature is pure frontend with no backend interaction.
- Do not modify the existing zone-highlight or finger-label behavior; the hands are additive.

## Plan

- [x] Step 1 — Red: create `frontend/src/lib/keyboard/hands.test.ts` with failing tests, and add failing tests for a new `fingerForChar` to `frontend/src/lib/keyboard/fingers.test.ts`. `hands.test.ts` covers: for each hand (`"left"`/`"right"`), a palm path exists and every expected finger code has a non-empty path string starting with `M` (left: `LP LR LM LI LT`; right: `RI RM RR RP RT`); the two hands' finger-code sets are disjoint and together cover all ten `Finger` codes; finger paths within one hand are unique (no shared path data). `fingers.test.ts` adds: `fingerForChar("d", "regular")` → `"LM"`, `fingerForChar("j", "regular")` → `"RI"`, `fingerForChar("j", "alternative")` → `"RM"` (alternative override), `fingerForChar(" ", "regular")` → `"RT"`, `fingerForChar("A", "regular")` → `"LP"` (shifted char resolves via its letter key), `fingerForChar("é", "regular")` → `null`, `fingerForChar("", "regular")` → `null`.
- [x] Step 2 — Green: implement `fingerForChar(char: string, method: FingerMethod): Finger | null` in `frontend/src/lib/keyboard/fingers.ts` (compose `charToKey` + `fingerForCode`, return null when unmappable) and create `frontend/src/lib/keyboard/hands.ts` exporting e.g. `HANDS: { left: HandGeometry; right: HandGeometry }` where `HandGeometry = { palm: string; fingers: Record<Finger, string> }` (only the hand's own finger codes present). Draw the left hand in a ~3u × 5u coordinate box, fingers pointing right; derive the right hand by mirroring (negate x) or write it explicitly — whichever produces clean path data. Run `cd frontend && deno task test`; all pass.
- [x] Step 3 — `frontend/src/lib/keyboard/Keyboard.svelte`: widen the SVG — compute `handArea = 3 * UNIT` and `handGap ≈ 0.5 * UNIT`, set `width = PADDING * 2 + handArea * 2 + handGap * 2 + maxWidth * UNIT`, shift the keyboard block's x by `handArea + handGap`, and extend the viewBox accordingly. Render `{#each}` over the left and right hand geometries translated into their areas (`<g class="hand" aria-hidden="true">` containing the palm path and one path per finger). Derive `activeFinger = $derived(fingerForChar(nextChar ?? "", method))` and add class `finger-active` to the matching finger path. Style: `.hand path { fill: none; stroke: #52525b; stroke-width: 1.5; }` and `.hand path.finger-active { stroke: #fbbf24; }` (same yellow as `.key.zone`; no fill). Verify the keys render at their previous on-screen position modulo the horizontal shift.
- [ ] Step 4 — Manual verification per the Validation section; adjust hand path data or `UNIT`/hand width if the scaled-down keyboard looks wrong or anything clips in the fixed-size window.

## Validation

```sh
cd frontend && deno task test
```

All unit tests pass, including the new `hands.test.ts` cases and the `fingerForChar` cases in `fingers.test.ts`.

```sh
cd frontend && deno task build
```

Build succeeds (catches Svelte template/type errors in `Keyboard.svelte`).

```sh
wails3 task dev
```

Manual checks in the app window:

1. Tutor page shows a grey wireframe hand on each side of the keyboard, fingers pointing at it; before typing, no finger is highlighted.
2. Type a few characters: the finger that types the next character is outlined in yellow (e.g. lesson 1 `df jk` → left middle, then left index, then right index, then right middle), while the text label and key-zone highlight keep working as before.
3. Press a key: the pressed key still flashes filled yellow, visually dominant over the hand outline.
4. Type a space: the right thumb highlights.
5. Type an uppercase or symbol character: the highlighted finger matches the character key's finger (shift finger not called out).
6. Toggle Regular/Alternative/Mozey in the picker: the highlighted finger changes accordingly for the same next character (e.g. `j` → right index under regular, right middle under alternative).
7. Finish a lesson: the hand highlight disappears (hands stay, all grey).
8. No clipping or scrollbars in the fixed-size window; the exercise card, finger label, and method picker still fit.
9. `cd frontend && deno task dev` in a plain browser: hands render and highlight correctly (no backend needed).

## Deviations & notes

- Hand geometry was tuned after a first render: fingers thickened (`FINGER_RADIUS` 9 → 10), finger rows tightened (y centers 26/61/96/131), palm enlarged (`54×142`, radius 22), and `HAND_SCALE` raised from 1.1 to 1.22 so the hands fill their flanking areas — the first version looked sparse next to the keys. Verified with a one-off headless-Chrome screenshot of the SVG (preview script since deleted): left middle highlighted for `d` (regular), right middle for `j` (alternative); both hands mirror correctly with thumbs at the bottom.
- `hands.ts` types `fingers` as `Partial<Record<Finger, string>>` (the plan's `Record<Finger, string>` with "only the hand's own codes present" is exactly a partial record) and additionally exports `HAND_BOX` (the 110×180 local coordinate box) so `Keyboard.svelte` can scale/center the hands without duplicating the dimensions.
- Follow-up request (same session): redesign the hands — fingers point straight up under the regular method and the hands tilt slightly inwards (8°, `handTilt` in `hands.ts`) under alternative/mozey; shape made more natural (tapered fingers of differing lengths on a knuckle arc, bezier palm with thenar bulge and wrist taper, thumb angling down-right towards the space bar, open finger bases merging into the palm). `Keyboard.svelte` applies the tilt as a rotate around each hand box center via `handTilt(method)`; `HAND_SCALE` is 1.1 with the new 128×200 hand box. Verified by headless-Chrome screenshots of both methods (left middle active for `d` regular, right middle for `j` alternative) — no viewBox clipping at the tilted corners.
- Second follow-up (same session): natural thumbs (angling up and out from the side of the palm instead of drooping down) and forearms below the wrist that visualize the Stamina wrist claim — regular keeps the hand upright so it kinks 14° against the outward-angled forearm (bent wrist), alternative/mozey tilt the hand by the same 14° (`handTilt` now returns `FOREARM_ANGLE`) so hand and forearm form one straight line. The tilt is baked into the per-method paths (`HANDS[method][side]`, rotated around the wrist pivot), so `Keyboard.svelte` no longer applies any rotation; `HandGeometry` gained a `forearm` path (never highlighted); hand box is 128×236 at scale 1.02. Verified by headless-Chrome screenshots of both methods.
- Third follow-up (same session): no line crossings — every appendage (fingers, thumb, forearm) is clipped to the sampled palm outline (`appendage` intersects each side line with the polyline and starts there, snapping to the nearest outline point when a side runs alongside it, e.g. the pinky's outer edge). `palmOutline(method, side)` is exported so a unit test asserts every appendage's start point sits on the outline (<0.5px). The forearm is mirror-only (never rotated with the hand) while its attachment points follow the rotated palm edge; a regression during this change briefly rotated the forearm too and was caught by the forearm-direction test.
- Fourth follow-up (same session): thumb enlarged (base/tip radius 12/9 → 14/11) to sit proportionally against the hand; forearm thickened (23/20) with a straight sleeve-like cut-off instead of a pointed cap — `appendage` gained a `cap: "round" | "flat"` option (fingers/thumb stay round) and `FOREARM_LENGTH` went 44 → 50 to keep the visible length. The forearm-direction test now asserts the flat cut (no `Q` command) and compares the cut corners across methods.
- Automated validation (`deno task test`, `deno task build`) and headless-Chrome SVG rendering pass; the in-app manual checks (Step 4 / Validation checks 1–8) were verified by the user at the window (confirmed 2026-12-13).
