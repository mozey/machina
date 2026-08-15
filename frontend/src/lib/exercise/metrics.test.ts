import { computeMetrics } from "./metrics.ts";
import type { ExerciseSnapshot, TypedChar } from "./engine.ts";

function assert(cond: boolean, msg?: string): asserts cond {
  if (!cond) throw new Error(msg ?? "assertion failed");
}

function snapshot(
  typed: TypedChar[],
  startTime: number | null,
  endTime: number | null,
  target = "placeholder",
): ExerciseSnapshot {
  return {
    phase: "finished",
    target,
    typed,
    index: typed.length,
    startTime,
    endTime,
  };
}

function assertEquals(actual: number, expected: number, msg?: string): void {
  if (actual !== expected) {
    throw new Error(`${msg ?? "assertEquals failed"}\n  expected: ${expected}\n  actual:   ${actual}`);
  }
}

Deno.test("counts correct and error entries", () => {
  const metrics = computeMetrics(
    snapshot(
      [
        { char: "a", correct: true },
        { char: "b", correct: false },
        { char: "c", correct: true },
      ],
      0,
      1000,
    ),
  );

  assertEquals(metrics.correctCount, 2);
  assertEquals(metrics.errorCount, 1);
  assertEquals(metrics.totalCount, 3);
});

Deno.test("accuracy is 100 for empty typed", () => {
  assertEquals(computeMetrics(snapshot([], null, null)).accuracyPct, 100);
});

Deno.test("accuracy rounds to one decimal", () => {
  // 1 correct / 3 total = 33.333... -> 33.3
  const metrics = computeMetrics(
    snapshot(
      [
        { char: "a", correct: true },
        { char: "b", correct: false },
        { char: "c", correct: false },
      ],
      0,
      1000,
    ),
  );
  assertEquals(metrics.accuracyPct, 33.3);
});

Deno.test("accuracy is 100 when all correct", () => {
  const metrics = computeMetrics(
    snapshot(
      [
        { char: "a", correct: true },
        { char: "b", correct: true },
      ],
      0,
      1000,
    ),
  );
  assertEquals(metrics.accuracyPct, 100);
});

Deno.test("elapsedMs is endTime minus startTime", () => {
  assertEquals(computeMetrics(snapshot([], 100, 250)).elapsedMs, 150);
});

Deno.test("elapsedMs is zero when times are missing", () => {
  assertEquals(computeMetrics(snapshot([], null, null)).elapsedMs, 0);
  assertEquals(computeMetrics(snapshot([], 100, null)).elapsedMs, 0);
});

Deno.test("wpm computes net words per minute", () => {
  // 10 correct, 0 errors = net 10 chars = 2 words over 1 minute -> 2 WPM.
  const typed: TypedChar[] = Array.from({ length: 10 }, () => ({
    char: "a",
    correct: true,
  }));
  assertEquals(computeMetrics(snapshot(typed, 0, 60000)).wpm, 2);
});

Deno.test("wpm subtracts errors", () => {
  // 5 correct - 5 errors = net 0 -> WPM 0.
  const typed: TypedChar[] = Array.from({ length: 10 }, (_, i) => ({
    char: "a",
    correct: i < 5,
  }));
  assertEquals(computeMetrics(snapshot(typed, 0, 60000)).wpm, 0);
});

Deno.test("wpm is zero when elapsedMs is zero", () => {
  const typed: TypedChar[] = [{ char: "a", correct: true }];
  assertEquals(computeMetrics(snapshot(typed, 0, 0)).wpm, 0);
});
