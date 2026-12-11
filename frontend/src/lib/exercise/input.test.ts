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

Deno.test("Ctrl held maps printable to ignore", () => {
  assertEquals(
    keyEventToAction("a", false, { ctrl: true, meta: false, alt: false }),
    { type: "ignore" },
  );
});

Deno.test("Meta held maps printable to ignore", () => {
  assertEquals(
    keyEventToAction("a", false, { ctrl: false, meta: true, alt: false }),
    { type: "ignore" },
  );
});

Deno.test("Alt held maps printable to ignore", () => {
  assertEquals(
    keyEventToAction("a", false, { ctrl: false, meta: false, alt: true }),
    { type: "ignore" },
  );
});

Deno.test("multiple modifiers held map printable to ignore", () => {
  assertEquals(
    keyEventToAction("a", false, { ctrl: true, meta: true, alt: true }),
    { type: "ignore" },
  );
});

Deno.test("Enter maps to ignore by default (single-line lessons)", () => {
  assertEquals(keyEventToAction("Enter", false), { type: "ignore" });
});

Deno.test("Enter maps to insert newline when allowNewline is set", () => {
  assertEquals(keyEventToAction("Enter", false, { ctrl: false, meta: false, alt: false }, { allowNewline: true }), {
    type: "insert",
    char: "\n",
  });
});

Deno.test("Enter with modifiers is ignored even when allowNewline is set", () => {
  assertEquals(
    keyEventToAction("Enter", false, { ctrl: true, meta: false, alt: false }, { allowNewline: true }),
    { type: "ignore" },
  );
  assertEquals(
    keyEventToAction("Enter", true, { ctrl: false, meta: false, alt: false }, { allowNewline: true }),
    { type: "ignore" },
  );
});

Deno.test("other multi-char keys stay ignored in both modes", () => {
  assertEquals(keyEventToAction("Shift", false, { ctrl: false, meta: false, alt: false }, { allowNewline: true }), {
    type: "ignore",
  });
});
