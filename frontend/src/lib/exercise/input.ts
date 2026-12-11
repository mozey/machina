/**
 * Maps a keyboard event's logical `key` (the character the user intended to
 * type) to an exercise action.
 *
 * This is intentionally separate from the on-screen keyboard, which highlights
 * the *physical* key from `KeyboardEvent.code`. Character matching must use
 * `event.key`, because it already reflects Shift and the user's logical layout.
 */
export type InputAction =
  | { type: "insert"; char: string }
  | { type: "backspace" }
  | { type: "ignore" };

export interface ModifierKeys {
  ctrl: boolean;
  meta: boolean;
  alt: boolean;
}

export interface KeyEventOptions {
  /** Maps Enter to an insert of "\n", for multi-line (custom) lessons. */
  allowNewline?: boolean;
}

export function keyEventToAction(
  key: string,
  repeat: boolean,
  modifiers: ModifierKeys = { ctrl: false, meta: false, alt: false },
  options: KeyEventOptions = {},
): InputAction {
  if (modifiers.ctrl || modifiers.meta || modifiers.alt) {
    return { type: "ignore" };
  }
  if (repeat) return { type: "ignore" };
  if (key === "Backspace") return { type: "backspace" };
  if (key === "Enter" && options.allowNewline) return { type: "insert", char: "\n" };
  if (key.length === 1) return { type: "insert", char: key };
  return { type: "ignore" };
}
