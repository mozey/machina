import { ANSI } from "./layout.ts";

function assertEquals<T>(actual: T, expected: T, msg?: string): void {
  if (JSON.stringify(actual) !== JSON.stringify(expected)) {
    throw new Error(
      `${msg ?? "assertEquals failed"}\n  expected: ${JSON.stringify(expected)}\n  actual:   ${JSON.stringify(actual)}`,
    );
  }
}

function keyByCode(code: string) {
  for (const row of ANSI.rows) {
    const key = row.find((k) => k.code === code);
    if (key) return key;
  }
  throw new Error(`key not found: ${code}`);
}

Deno.test("ANSI layout: every row is 15 key units wide", () => {
  for (const [index, row] of ANSI.rows.entries()) {
    const total = row.reduce((sum, key) => sum + key.w, 0);
    assertEquals(total, 15, `row ${index} total width`);
  }
});

Deno.test("ANSI layout: Space is 6.25u", () => {
  assertEquals(keyByCode("Space").w, 6.25);
});

Deno.test("ANSI layout: Enter is 2.25u", () => {
  assertEquals(keyByCode("Enter").w, 2.25);
});

Deno.test("ANSI layout: Backspace is 2u", () => {
  assertEquals(keyByCode("Backspace").w, 2);
});

Deno.test("ANSI layout: every key has a hand and finger", () => {
  for (const row of ANSI.rows) {
    for (const key of row) {
      if (!key.hand || !key.finger) {
        throw new Error(`key ${key.code} is missing hand/finger`);
      }
    }
  }
});
