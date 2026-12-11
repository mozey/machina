import { createExercise } from "./engine.ts";

function assert(cond: boolean, msg?: string): asserts cond {
  if (!cond) throw new Error(msg ?? "assertion failed");
}

function assertEquals<T>(actual: T, expected: T, msg?: string): void {
  if (JSON.stringify(actual) !== JSON.stringify(expected)) {
    throw new Error(
      `${msg ?? "assertEquals failed"}\n  expected: ${JSON.stringify(expected)}\n  actual:   ${JSON.stringify(actual)}`,
    );
  }
}

/** Fake clock that returns the sequence of values passed in. */
function fakeClock(...times: number[]): () => number {
  let i = 0;
  return () => {
    const value = times[Math.min(i, times.length - 1)];
    i += 1;
    return value;
  };
}

Deno.test("empty target throws at construction", () => {
  let threw = false;
  try {
    createExercise("");
  } catch {
    threw = true;
  }
  assert(threw, "createExercise('') should throw");
});

Deno.test("ready -> running -> finished transition", () => {
  const ex = createExercise("ab", fakeClock(10, 20));
  assert(ex.snapshot().phase === "ready");

  ex.insert("a");
  assert(ex.snapshot().phase === "running");
  assert(ex.snapshot().startTime === 10);

  ex.insert("b");
  const snap = ex.snapshot();
  assert(snap.phase === "finished");
  assert(snap.endTime === 20);
});

Deno.test("marks characters correct and incorrect", () => {
  const ex = createExercise("ab");
  ex.insert("a");
  ex.insert("x");
  assertEquals(ex.snapshot().typed, [
    { char: "a", correct: true },
    { char: "x", correct: false },
  ]);
});

Deno.test("finishes after target.length insertions", () => {
  const ex = createExercise("cat");
  ex.insert("c");
  ex.insert("a");
  assert(ex.snapshot().phase === "running");
  ex.insert("t");
  assert(ex.snapshot().phase === "finished");
});

Deno.test("backspace reverts the last entry", () => {
  const ex = createExercise("abc");
  ex.insert("a");
  ex.insert("x");
  ex.backspace();
  assertEquals(ex.snapshot().typed, [{ char: "a", correct: true }]);
  assert(ex.snapshot().index === 1);
});

Deno.test("backspace is a no-op when typed is empty", () => {
  const ex = createExercise("ab");
  ex.backspace();
  assert(ex.snapshot().index === 0);
  assert(ex.snapshot().phase === "ready");
});

Deno.test("backspace is a no-op when finished", () => {
  const ex = createExercise("a");
  ex.insert("a");
  assert(ex.snapshot().phase === "finished");
  ex.backspace();
  assert(ex.snapshot().index === 1);
  assert(ex.snapshot().typed.length === 1);
});

Deno.test("insert is a no-op when finished", () => {
  const ex = createExercise("a");
  ex.insert("a");
  ex.insert("b");
  assert(ex.snapshot().index === 1);
  assert(ex.snapshot().typed.length === 1);
});

Deno.test("reset restores ready with empty typed and null times", () => {
  const ex = createExercise("ab", fakeClock(5, 6));
  ex.insert("a");
  ex.insert("b");
  assert(ex.snapshot().phase === "finished");

  ex.reset();
  const snap = ex.snapshot();
  assert(snap.phase === "ready");
  assert(snap.typed.length === 0);
  assert(snap.index === 0);
  assert(snap.startTime === null);
  assert(snap.endTime === null);
});

// Restore: an in-progress run is seeded from a persisted typed array.
Deno.test("restore seeds running phase with typed preserved and no timer", () => {
  const initial = [
    { char: "c", correct: true },
    { char: "x", correct: false },
  ];
  const ex = createExercise("cat", fakeClock(99), { typed: initial });
  const snap = ex.snapshot();
  assert(snap.phase === "running");
  assertEquals(snap.typed, initial);
  assert(snap.index === 2);
  assert(snap.startTime === null);
  assert(snap.endTime === null);
});

Deno.test("restore starts the timer on the first post-resume insert", () => {
  const ex = createExercise("cat", fakeClock(99, 120), {
    typed: [{ char: "c", correct: true }],
  });
  assert(ex.snapshot().startTime === null);

  ex.insert("a");
  assert(ex.snapshot().startTime === 99);
  assert(ex.snapshot().phase === "running");
});

Deno.test("restore finishes the run when the remaining characters are typed", () => {
  const ex = createExercise("cat", fakeClock(99, 120), {
    typed: [{ char: "c", correct: true }],
  });
  ex.insert("a");
  ex.insert("t");
  const snap = ex.snapshot();
  assert(snap.phase === "finished");
  assert(snap.endTime === 120);
  assert(snap.index === 3);
});

Deno.test("backspace after restore pops the last entry", () => {
  const ex = createExercise("cat", fakeClock(99), {
    typed: [
      { char: "c", correct: true },
      { char: "x", correct: false },
    ],
  });
  ex.backspace();
  assertEquals(ex.snapshot().typed, [{ char: "c", correct: true }]);
  assert(ex.snapshot().index === 1);
  assert(ex.snapshot().phase === "running");
});

Deno.test("reset after restore returns to the pristine ready state", () => {
  const ex = createExercise("cat", fakeClock(99), {
    typed: [{ char: "c", correct: true }],
  });
  ex.reset();
  const snap = ex.snapshot();
  assert(snap.phase === "ready");
  assert(snap.typed.length === 0);
  assert(snap.index === 0);
  assert(snap.startTime === null);
  assert(snap.endTime === null);
});

Deno.test("restore throws when typed length is not shorter than target", () => {
  let threw = false;
  try {
    createExercise("cat", fakeClock(99), {
      typed: [
        { char: "c", correct: true },
        { char: "a", correct: true },
        { char: "t", correct: true },
      ],
    });
  } catch {
    threw = true;
  }
  assert(threw, "typed.length === target.length should throw");

  threw = false;
  try {
    createExercise("cat", fakeClock(99), {
      typed: [
        { char: "c", correct: true },
        { char: "a", correct: true },
        { char: "t", correct: true },
        { char: "s", correct: false },
      ],
    });
  } catch {
    threw = true;
  }
  assert(threw, "typed.length > target.length should throw");
});
