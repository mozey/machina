import { ANSI, type Row } from "./layout.ts";
import {
  DEFAULT_ANSI_STAGGER,
  layoutPositions,
  rowPositions,
} from "./geometry.ts";

function assertEquals<T>(actual: T, expected: T, msg?: string): void {
  if (JSON.stringify(actual) !== JSON.stringify(expected)) {
    throw new Error(
      `${msg ?? "assertEquals failed"}\n  expected: ${JSON.stringify(expected)}\n  actual:   ${JSON.stringify(actual)}`,
    );
  }
}

const row: Row = [
  { code: "KeyA", label: "A", w: 1, hand: "left", finger: "LP" },
  { code: "KeyB", label: "B", w: 2, hand: "left", finger: "LR" },
  { code: "KeyC", label: "C", w: 1.5, hand: "left", finger: "LM" },
];

Deno.test("rowPositions accumulates widths with no stagger", () => {
  assertEquals(
    rowPositions(row).map((p) => p.x),
    [0, 1, 3],
  );
});

Deno.test("rowPositions applies stagger to the first key", () => {
  assertEquals(
    rowPositions(row, 0.5).map((p) => p.x),
    [0.5, 1.5, 3.5],
  );
});

Deno.test("default ANSI stagger matches the spec", () => {
  assertEquals(DEFAULT_ANSI_STAGGER, {
    0: 0,
    1: 0.25,
    2: 0.5,
    3: 0.75,
    4: 1.25,
  });
});

Deno.test("layoutPositions applies default stagger per row", () => {
  const positions = layoutPositions(ANSI);
  assertEquals(
    positions.map((r) => r[0].x),
    [0, 0.25, 0.5, 0.75, 1.25],
  );
});
