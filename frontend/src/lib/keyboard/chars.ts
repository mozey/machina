/**
 * Character → physical key mapping for a US ANSI layout.
 *
 * Maps a character to the `KeyboardEvent.code` of the key that produces it,
 * plus whether Shift is held. Used to derive finger/zone hints for the next
 * character in an exercise.
 */

export interface CharKey {
  code: string;
  shift: boolean;
}

const LETTERS = "abcdefghijklmnopqrstuvwxyz";

const UNSHIFTED_SYMBOLS: Record<string, string> = {
  "`": "Backquote",
  "-": "Minus",
  "=": "Equal",
  "[": "BracketLeft",
  "]": "BracketRight",
  "\\": "Backslash",
  ";": "Semicolon",
  "'": "Quote",
  ",": "Comma",
  ".": "Period",
  "/": "Slash",
};

// Shifted symbols keyed by the shifted character; the value is the unshifted
// symbol whose key produces it.
const SHIFTED_SYMBOLS: Record<string, string> = {
  "~": "Backquote",
  "!": "Digit1",
  "@": "Digit2",
  "#": "Digit3",
  $: "Digit4",
  "%": "Digit5",
  "^": "Digit6",
  "&": "Digit7",
  "*": "Digit8",
  "(": "Digit9",
  ")": "Digit0",
  _: "Minus",
  "+": "Equal",
  "{": "BracketLeft",
  "}": "BracketRight",
  "|": "Backslash",
  ":": "Semicolon",
  '"': "Quote",
  "<": "Comma",
  ">": "Period",
  "?": "Slash",
};

export function charToKey(char: string): CharKey | null {
  // Guard against empty (or multi-char) input: `LETTERS.includes("")` is
  // true, which would otherwise yield a bogus `{ code: "Key" }` mapping.
  if (char.length !== 1) return null;

  if (char === " ") return { code: "Space", shift: false };
  if (char === "\n") return { code: "Enter", shift: false };

  const lower = char.toLowerCase();
  if (LETTERS.includes(lower)) {
    return { code: `Key${lower.toUpperCase()}`, shift: char !== lower };
  }

  if (/^[0-9]$/.test(char)) return { code: `Digit${char}`, shift: false };

  const unshifted = UNSHIFTED_SYMBOLS[char];
  if (unshifted) return { code: unshifted, shift: false };

  const shifted = SHIFTED_SYMBOLS[char];
  if (shifted) return { code: shifted, shift: true };

  return null;
}
