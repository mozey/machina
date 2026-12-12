/**
 * Finger assignment and work-zone derivation for the on-screen keyboard.
 *
 * Two base methods plus a variation are supported:
 * - `"regular"`: classic touch typing, home row `ASDF` / `JKL;` — the per-key
 *   `finger` field in `layout.ts` already encodes this.
 * - `"alternative"`: Stamina-style positioning, home keys `SDFV` / `NJKL`
 *   (index fingers rest one key lower for a more natural hand angle). Expressed
 *   as an explicit override table on top of the traditional mapping.
 * - `"mozey"`: a variation on the alternative method with the same home keys
 *   but shifted zone boundaries (see `MOZEY_OVERRIDE`).
 *
 * Pure, framework-free data and helpers; `Keyboard.svelte` renders what these
 * derive.
 */

import { ANSI, type Finger } from "./layout.ts";
import { charToKey } from "./chars.ts";

export type FingerMethod = "regular" | "alternative" | "mozey";

/**
 * Keys whose finger assignment differs from the traditional one under the
 * alternative method. Home keys: left `S D F V` (pinky, ring, middle, index),
 * right `N J K L` (index, middle, ring, pinky). Thumbs are unchanged.
 */
const ALTERNATIVE_OVERRIDE: Record<string, Finger> = {
  // Left pinky
  Digit1: "LP",
  Digit2: "LP",
  KeyW: "LP",
  KeyS: "LP",
  // Left ring
  Digit3: "LR",
  KeyE: "LR",
  KeyD: "LR",
  // Left middle
  Digit4: "LM",
  Digit5: "LM",
  KeyR: "LM",
  KeyT: "LM",
  KeyF: "LM",
  KeyG: "LM",
  // Left index
  Digit6: "LI",
  KeyV: "LI",
  KeyB: "LI",
  // Right index
  KeyN: "RI",
  KeyM: "RI",
  // Right middle
  Digit7: "RM",
  KeyY: "RM",
  KeyU: "RM",
  KeyH: "RM",
  KeyJ: "RM",
  // Right ring
  KeyI: "RR",
  KeyK: "RR",
  Comma: "RR",
  // Right pinky
  KeyO: "RP",
  KeyL: "RP",
};

/**
 * Mozey positioning: a variation on the alternative method with the same home
 * keys `SDFV` / `NJKL`, but shifted zone boundaries — the left index takes
 * only `G` from the left middle (`T` stays with the left middle), the right
 * index takes `6 Y H` (`6` from the left index, `Y H` from the right middle),
 * the right middle takes `M`, and the right ring takes `8`. Punctuation keeps
 * its alternative assignment; the scale lesson drills digits and letters only.
 */
const MOZEY_OVERRIDE: Record<string, Finger> = {
  ...ALTERNATIVE_OVERRIDE,
  KeyG: "LI",
  Digit6: "RI",
  KeyY: "RI",
  KeyH: "RI",
  KeyM: "RM",
  Digit8: "RR",
};

export function fingerForCode(code: string, method: FingerMethod): Finger {
  const key = ANSI.rows.flat().find((k) => k.code === code);
  if (!key) throw new Error(`unknown key code: ${code}`);
  if (method === "regular") return key.finger;
  const override = method === "alternative" ? ALTERNATIVE_OVERRIDE : MOZEY_OVERRIDE;
  return override[code] ?? key.finger;
}

/**
 * All key codes belonging to the work zone of the finger that types `char`.
 * Thumb keys cover both thumbs' zones (either thumb can press the spacebar).
 * Returns null when the character is not producible on the layout.
 */
export function zoneCodesForChar(
  char: string,
  method: FingerMethod,
): readonly string[] | null {
  const fingers = fingersForChar(char, method);
  if (!fingers) return null;
  const set = new Set(fingers);
  return ANSI.rows
    .flat()
    .filter((k) => set.has(fingerForCode(k.code, method)))
    .map((k) => k.code);
}

/**
 * Finger that types `char` under `method`; null when the character is not
 * producible on the layout. Drives the wireframe-hand highlight.
 */
export function fingerForChar(
  char: string,
  method: FingerMethod,
): Finger | null {
  const mapped = charToKey(char);
  if (!mapped) return null;
  return fingerForCode(mapped.code, method);
}

/** Fingers whose keys are pressed with a thumb; either thumb works for both. */
const THUMB_FINGERS: readonly Finger[] = ["LT", "RT"];

function isThumb(finger: Finger): boolean {
  return finger === "LT" || finger === "RT";
}

/**
 * Fingers that may type `char`: both thumbs for thumb keys (either thumb can
 * press the spacebar), otherwise the single assigned finger. Null when the
 * character is not producible on the layout. Drives the hand highlight and
 * the finger label.
 */
export function fingersForChar(
  char: string,
  method: FingerMethod,
): readonly Finger[] | null {
  const finger = fingerForChar(char, method);
  if (!finger) return null;
  return isThumb(finger) ? THUMB_FINGERS : [finger];
}

/**
 * Display label for the finger(s) that type `char`; both thumbs share one
 * label since either can be used. Null when the character is unmappable.
 */
export function fingerLabelForChar(
  char: string,
  method: FingerMethod,
): string | null {
  const fingers = fingersForChar(char, method);
  if (!fingers) return null;
  return fingers.length === 1 ? FINGER_LABELS[fingers[0]] : "Thumbs";
}

export const FINGER_LABELS: Record<Finger, string> = {
  LP: "Left pinky",
  LR: "Left ring",
  LM: "Left middle",
  LI: "Left index",
  LT: "Left thumb",
  RT: "Right thumb",
  RI: "Right index",
  RM: "Right middle",
  RR: "Right ring",
  RP: "Right pinky",
};
