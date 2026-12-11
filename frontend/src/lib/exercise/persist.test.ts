import { serializeExerciseState, parseExerciseState } from "./persist.ts";
import type { Lesson } from "./lesson.ts";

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

const LESSON: Lesson = {
  id: "home-fj",
  title: "Home row — f and j",
  text: "fff jjj",
  category: "home-row",
};

const OTHER_LESSON: Lesson = {
  id: "numbers",
  title: "Numbers row",
  text: "1234",
  category: "numbers",
};

Deno.test("serialize includes lessonId and typed array", () => {
  const json = serializeExerciseState("home-fj", [
    { char: "f", correct: true },
    { char: "x", correct: false },
  ]);
  const parsed = JSON.parse(json);
  assertEquals(parsed, {
    lessonId: "home-fj",
    typed: [
      { char: "f", correct: true },
      { char: "x", correct: false },
    ],
  });
});

Deno.test("serialize includes empty typed (how Restart cancels the slot)", () => {
  const parsed = JSON.parse(serializeExerciseState("home-fj", []));
  assertEquals(parsed, { lessonId: "home-fj", typed: [] });
});

Deno.test("serialize round-trips through parse", () => {
  const typed = [
    { char: "f", correct: true },
    { char: "x", correct: false },
  ];
  const parsed = parseExerciseState(
    serializeExerciseState("home-fj", typed),
    [LESSON],
  );
  assertEquals(parsed, { lessonId: "home-fj", typed });
});

Deno.test("parse returns null for undefined", () => {
  assert(parseExerciseState(undefined, [LESSON]) === null);
});

Deno.test("parse returns null for unparseable JSON", () => {
  assert(parseExerciseState("not json", [LESSON]) === null);
});

Deno.test("parse returns null for unknown lessonId", () => {
  const json = serializeExerciseState("no-such-lesson", [
    { char: "f", correct: true },
  ]);
  assert(parseExerciseState(json, [LESSON]) === null);
});

Deno.test("parse returns null for empty typed", () => {
  const json = serializeExerciseState("home-fj", []);
  assert(parseExerciseState(json, [LESSON]) === null);
});

Deno.test("parse returns null when typed length equals target length", () => {
  const json = serializeExerciseState("home-fj", [
    { char: "f", correct: true },
    { char: "f", correct: true },
    { char: "f", correct: true },
    { char: " ", correct: true },
    { char: "j", correct: true },
    { char: "j", correct: true },
    { char: "j", correct: true },
  ]);
  assert(parseExerciseState(json, [LESSON]) === null);
});

Deno.test("parse returns null when typed length exceeds target length", () => {
  const json = serializeExerciseState("numbers", [
    { char: "1", correct: true },
    { char: "2", correct: true },
    { char: "3", correct: true },
    { char: "4", correct: true },
    { char: "5", correct: false },
  ]);
  assert(parseExerciseState(json, [LESSON, OTHER_LESSON]) === null);
});

Deno.test("parse returns null for non-string char entries", () => {
  const json = JSON.stringify({
    lessonId: "home-fj",
    typed: [{ char: 1, correct: true }],
  });
  assert(parseExerciseState(json, [LESSON]) === null);
});

Deno.test("parse returns null for non-boolean correct entries", () => {
  const json = JSON.stringify({
    lessonId: "home-fj",
    typed: [{ char: "f", correct: "yes" }],
  });
  assert(parseExerciseState(json, [LESSON]) === null);
});

Deno.test("parse returns null for non-array typed", () => {
  const json = JSON.stringify({ lessonId: "home-fj", typed: "fff" });
  assert(parseExerciseState(json, [LESSON]) === null);
});

Deno.test("parse returns null for non-object JSON values", () => {
  assert(parseExerciseState("42", [LESSON]) === null);
  assert(parseExerciseState("\"str\"", [LESSON]) === null);
  assert(parseExerciseState("null", [LESSON]) === null);
});

Deno.test("parse returns the state for a valid partial run", () => {
  const json = JSON.stringify({
    lessonId: "home-fj",
    typed: [
      { char: "f", correct: true },
      { char: "x", correct: false },
    ],
  });
  assertEquals(parseExerciseState(json, [LESSON]), {
    lessonId: "home-fj",
    typed: [
      { char: "f", correct: true },
      { char: "x", correct: false },
    ],
  });
});
