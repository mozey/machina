/**
 * Finger assignment and work-zone derivation for the on-screen keyboard.
 *
 * Two methods are supported:
 * - `"regular"`: classic touch typing, home row `ASDF` / `JKL;` — the per-key
 *   `finger` field in `layout.ts` already encodes this.
 * - `"alternative"`: Stamina-style positioning, home keys `SDFV` / `NJKL`
 *   (index fingers rest one key lower for a more natural hand angle). Expressed
 *   as an explicit override table on top of the traditional mapping.
 *
 * Pure, framework-free data and helpers; `Keyboard.svelte` renders what these
 * derive.
 */

import { ANSI, type Finger } from "./layout.ts";
import { charToKey } from "./chars.ts";

export type FingerMethod = "regular" | "alternative";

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

export function fingerForCode(code: string, method: FingerMethod): Finger {
  const key = ANSI.rows.flat().find((k) => k.code === code);
  if (!key) throw new Error(`unknown key code: ${code}`);
  if (method === "alternative") {
    return ALTERNATIVE_OVERRIDE[code] ?? key.finger;
  }
  return key.finger;
}

/**
 * All key codes belonging to the work zone of the finger that types `char`.
 * Returns null when the character is not producible on the layout.
 */
export function zoneCodesForChar(
  char: string,
  method: FingerMethod,
): readonly string[] | null {
  const mapped = charToKey(char);
  if (!mapped) return null;
  const finger = fingerForCode(mapped.code, method);
  return ANSI.rows
    .flat()
    .filter((k) => fingerForCode(k.code, method) === finger)
    .map((k) => k.code);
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
