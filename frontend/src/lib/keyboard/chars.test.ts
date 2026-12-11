import { charToKey } from "./chars.ts";

function assertEquals<T>(actual: T, expected: T, msg?: string): void {
  if (JSON.stringify(actual) !== JSON.stringify(expected)) {
    throw new Error(
      `${msg ?? "assertEquals failed"}\n  expected: ${JSON.stringify(expected)}\n  actual:   ${JSON.stringify(actual)}`,
    );
  }
}

Deno.test("charToKey: lowercase letters map without shift", () => {
  assertEquals(charToKey("a"), { code: "KeyA", shift: false });
  assertEquals(charToKey("z"), { code: "KeyZ", shift: false });
});

Deno.test("charToKey: uppercase letters map with shift", () => {
  assertEquals(charToKey("A"), { code: "KeyA", shift: true });
  assertEquals(charToKey("Z"), { code: "KeyZ", shift: true });
});

Deno.test("charToKey: digits map to Digit codes", () => {
  assertEquals(charToKey("5"), { code: "Digit5", shift: false });
  assertEquals(charToKey("0"), { code: "Digit0", shift: false });
});

Deno.test("charToKey: unshifted symbol row", () => {
  assertEquals(charToKey("`"), { code: "Backquote", shift: false });
  assertEquals(charToKey("-"), { code: "Minus", shift: false });
  assertEquals(charToKey("="), { code: "Equal", shift: false });
  assertEquals(charToKey("["), { code: "BracketLeft", shift: false });
  assertEquals(charToKey("]"), { code: "BracketRight", shift: false });
  assertEquals(charToKey("\\"), { code: "Backslash", shift: false });
  assertEquals(charToKey(";"), { code: "Semicolon", shift: false });
  assertEquals(charToKey("'"), { code: "Quote", shift: false });
  assertEquals(charToKey(","), { code: "Comma", shift: false });
  assertEquals(charToKey("."), { code: "Period", shift: false });
  assertEquals(charToKey("/"), { code: "Slash", shift: false });
});

Deno.test("charToKey: shifted symbol row", () => {
  assertEquals(charToKey("~"), { code: "Backquote", shift: true });
  assertEquals(charToKey("!"), { code: "Digit1", shift: true });
  assertEquals(charToKey("@"), { code: "Digit2", shift: true });
  assertEquals(charToKey("#"), { code: "Digit3", shift: true });
  assertEquals(charToKey("$"), { code: "Digit4", shift: true });
  assertEquals(charToKey("%"), { code: "Digit5", shift: true });
  assertEquals(charToKey("^"), { code: "Digit6", shift: true });
  assertEquals(charToKey("&"), { code: "Digit7", shift: true });
  assertEquals(charToKey("*"), { code: "Digit8", shift: true });
  assertEquals(charToKey("("), { code: "Digit9", shift: true });
  assertEquals(charToKey(")"), { code: "Digit0", shift: true });
  assertEquals(charToKey("_"), { code: "Minus", shift: true });
  assertEquals(charToKey("+"), { code: "Equal", shift: true });
  assertEquals(charToKey("{"), { code: "BracketLeft", shift: true });
  assertEquals(charToKey("}"), { code: "BracketRight", shift: true });
  assertEquals(charToKey("|"), { code: "Backslash", shift: true });
  assertEquals(charToKey(":"), { code: "Semicolon", shift: true });
  assertEquals(charToKey('"'), { code: "Quote", shift: true });
  assertEquals(charToKey("<"), { code: "Comma", shift: true });
  assertEquals(charToKey(">"), { code: "Period", shift: true });
  assertEquals(charToKey("?"), { code: "Slash", shift: true });
});

Deno.test("charToKey: space and newline", () => {
  assertEquals(charToKey(" "), { code: "Space", shift: false });
  assertEquals(charToKey("\n"), { code: "Enter", shift: false });
});

Deno.test("charToKey: unknown characters return null", () => {
  assertEquals(charToKey(""), null);
  assertEquals(charToKey("é"), null);
  assertEquals(charToKey("\t"), null);
  assertEquals(charToKey("“"), null);
});
