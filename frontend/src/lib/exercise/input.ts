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

export function keyEventToAction(key: string, repeat: boolean): InputAction {
  if (repeat) return { type: "ignore" };
  if (key === "Backspace") return { type: "backspace" };
  if (key.length === 1) return { type: "insert", char: key };
  return { type: "ignore" };
}
