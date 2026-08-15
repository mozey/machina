import { keyEventToAction } from "./input.ts";

function assertEquals<T>(actual: T, expected: T, msg?: string): void {
  if (JSON.stringify(actual) !== JSON.stringify(expected)) {
    throw new Error(
      `${msg ?? "assertEquals failed"}\n  expected: ${JSON.stringify(expected)}\n  actual:   ${JSON.stringify(actual)}`,
    );
  }
}

Deno.test("lowercase letter maps to insert", () => {
  assertEquals(keyEventToAction("a", false), { type: "insert", char: "a" });
});

Deno.test("uppercase letter maps to insert", () => {
  assertEquals(keyEventToAction("A", false), { type: "insert", char: "A" });
});

Deno.test("space maps to insert", () => {
  assertEquals(keyEventToAction(" ", false), { type: "insert", char: " " });
});

Deno.test("digit maps to insert", () => {
  assertEquals(keyEventToAction("7", false), { type: "insert", char: "7" });
});

Deno.test("Backspace maps to backspace", () => {
  assertEquals(keyEventToAction("Backspace", false), { type: "backspace" });
});

Deno.test("repeat maps to ignore", () => {
  assertEquals(keyEventToAction("a", true), { type: "ignore" });
});

Deno.test("named key maps to ignore", () => {
  assertEquals(keyEventToAction("Shift", false), { type: "ignore" });
});
