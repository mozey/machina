/**
 * Physical keyboard layout model and ANSI data.
 *
 * The layout is expressed on a unit grid: `w` is the key width in key units
 * (1u = one standard alphanumeric key). Highlighting is keyed on
 * `KeyboardEvent.code`, which identifies the *physical* key regardless of the
 * user's logical (language) layout, so `code` is the stable identity used
 * everywhere.
 */

export type Finger =
  | "LP" // left pinky
  | "LR" // left ring
  | "LM" // left middle
  | "LI" // left index
  | "LT" // left thumb
  | "RT" // right thumb
  | "RI" // right index
  | "RM" // right middle
  | "RR" // right ring
  | "RP"; // right pinky

export type Hand = "left" | "right";

export interface Key {
  /** `KeyboardEvent.code` value, e.g. `"KeyA"`, `"Semicolon"`. */
  code: string;
  /** Cap label to render. Canonical QWERTY labels ship for now. */
  label: string;
  /** Width in key units (1u = one alphanumeric key). */
  w: number;
  hand: Hand;
  finger: Finger;
}

export type Row = Key[];

export interface PhysicalLayout {
  name: string;
  rows: Row[];
}

function key(
  code: string,
  label: string,
  w: number,
  hand: Hand,
  finger: Finger,
): Key {
  return { code, label, w, hand, finger };
}

export const ANSI: PhysicalLayout = {
  name: "ansi",
  rows: [
    // Number row
    [
      key("Backquote", "`", 1, "left", "LP"),
      key("Digit1", "1", 1, "left", "LP"),
      key("Digit2", "2", 1, "left", "LR"),
      key("Digit3", "3", 1, "left", "LM"),
      key("Digit4", "4", 1, "left", "LI"),
      key("Digit5", "5", 1, "left", "LI"),
      key("Digit6", "6", 1, "right", "RI"),
      key("Digit7", "7", 1, "right", "RI"),
      key("Digit8", "8", 1, "right", "RM"),
      key("Digit9", "9", 1, "right", "RR"),
      key("Digit0", "0", 1, "right", "RP"),
      key("Minus", "-", 1, "right", "RP"),
      key("Equal", "=", 1, "right", "RP"),
      key("Backspace", "Backspace", 2, "right", "RP"),
    ],
    // QWERTY row
    [
      key("Tab", "Tab", 1.5, "left", "LP"),
      key("KeyQ", "Q", 1, "left", "LP"),
      key("KeyW", "W", 1, "left", "LR"),
      key("KeyE", "E", 1, "left", "LM"),
      key("KeyR", "R", 1, "left", "LI"),
      key("KeyT", "T", 1, "left", "LI"),
      key("KeyY", "Y", 1, "right", "RI"),
      key("KeyU", "U", 1, "right", "RI"),
      key("KeyI", "I", 1, "right", "RM"),
      key("KeyO", "O", 1, "right", "RR"),
      key("KeyP", "P", 1, "right", "RP"),
      key("BracketLeft", "[", 1, "right", "RP"),
      key("BracketRight", "]", 1, "right", "RP"),
      key("Backslash", "\\", 1.5, "right", "RP"),
    ],
    // Home row
    [
      key("CapsLock", "Caps", 1.75, "left", "LP"),
      key("KeyA", "A", 1, "left", "LP"),
      key("KeyS", "S", 1, "left", "LR"),
      key("KeyD", "D", 1, "left", "LM"),
      key("KeyF", "F", 1, "left", "LI"),
      key("KeyG", "G", 1, "left", "LI"),
      key("KeyH", "H", 1, "right", "RI"),
      key("KeyJ", "J", 1, "right", "RI"),
      key("KeyK", "K", 1, "right", "RM"),
      key("KeyL", "L", 1, "right", "RR"),
      key("Semicolon", ";", 1, "right", "RP"),
      key("Quote", "'", 1, "right", "RP"),
      key("Enter", "Enter", 2.25, "right", "RP"),
    ],
    // Bottom row
    [
      key("ShiftLeft", "Shift", 2.25, "left", "LP"),
      key("KeyZ", "Z", 1, "left", "LP"),
      key("KeyX", "X", 1, "left", "LR"),
      key("KeyC", "C", 1, "left", "LM"),
      key("KeyV", "V", 1, "left", "LI"),
      key("KeyB", "B", 1, "left", "LI"),
      key("KeyN", "N", 1, "right", "RI"),
      key("KeyM", "M", 1, "right", "RI"),
      key("Comma", ",", 1, "right", "RM"),
      key("Period", ".", 1, "right", "RR"),
      key("Slash", "/", 1, "right", "RP"),
      key("ShiftRight", "Shift", 2.75, "right", "RP"),
    ],
    // Space row
    [
      key("ControlLeft", "Ctrl", 1.25, "left", "LP"),
      key("MetaLeft", "Meta", 1.25, "left", "LP"),
      key("AltLeft", "Alt", 1.25, "left", "LT"),
      key("Space", "", 6.25, "right", "RT"),
      key("AltRight", "Alt", 1.25, "right", "RT"),
      key("MetaRight", "Meta", 1.25, "right", "RP"),
      key("ContextMenu", "Menu", 1.25, "right", "RP"),
      key("ControlRight", "Ctrl", 1.25, "right", "RP"),
    ],
  ],
};
