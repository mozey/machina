import { DEFAULT_LESSON, LESSONS, nextLessonId, prevLessonId } from "./lessons.ts";
import type { Lesson, LessonCategory } from "../exercise/lesson.ts";
import { ANSI, type Finger } from "../keyboard/layout.ts";
import { charToKey } from "../keyboard/chars.ts";
import { fingerForCode, type FingerMethod } from "../keyboard/fingers.ts";

function assert(cond: boolean, msg?: string): asserts cond {
  if (!cond) throw new Error(msg ?? "assertion failed");
}

const CATEGORY_ORDER: LessonCategory[] = [
  "home-row",
  "top-row",
  "bottom-row",
  "numbers",
  "words",
  "mixed",
  "sentences",
  "scales",
];

Deno.test("LESSONS is non-empty", () => {
  assert(LESSONS.length > 0);
});

Deno.test("every lesson has a non-empty kebab-case id, title, and text", () => {
  for (const lesson of LESSONS) {
    assert(lesson.id.length > 0, `id is non-empty (${lesson.id})`);
    assert(/^[a-z0-9]+(-[a-z0-9]+)*$/.test(lesson.id), `id is kebab-case: ${lesson.id}`);
    assert(lesson.title.length > 0, `title is non-empty (${lesson.id})`);
    assert(lesson.text.length > 0, `text is non-empty (${lesson.id})`);
  }
});

Deno.test("every lesson has an allowed category", () => {
  for (const lesson of LESSONS) {
    assert(
      CATEGORY_ORDER.includes(lesson.category),
      `category is allowed: ${lesson.id} has ${lesson.category}`,
    );
  }
});

Deno.test("lesson ids are unique", () => {
  const ids = new Set(LESSONS.map((l) => l.id));
  assert(ids.size === LESSONS.length, "ids are unique");
});

Deno.test("lessons are grouped by category in canonical order", () => {
  const seen: LessonCategory[] = [];
  for (const lesson of LESSONS) {
    if (seen[seen.length - 1] !== lesson.category) {
      assert(
        !seen.includes(lesson.category),
        `category ${lesson.category} appears in more than one block`,
      );
      seen.push(lesson.category);
    }
  }
  const ranks = seen.map((c) => CATEGORY_ORDER.indexOf(c));
  for (let i = 1; i < ranks.length; i++) {
    assert(ranks[i] > ranks[i - 1], `categories are in canonical order at ${seen[i]}`);
  }
});

Deno.test("DEFAULT_LESSON is the first lesson", () => {
  assert(DEFAULT_LESSON === LESSONS[0]);
});

Deno.test("nextLessonId returns the adjacent id or null at the end", () => {
  assert(nextLessonId(LESSONS[0].id) === LESSONS[1].id);
  assert(nextLessonId(LESSONS[LESSONS.length - 1].id) === null);
  assert(nextLessonId("no-such-lesson") === null);
});

Deno.test("prevLessonId returns the adjacent id or null at the start", () => {
  assert(prevLessonId(LESSONS[LESSONS.length - 1].id) === LESSONS[LESSONS.length - 2].id);
  assert(prevLessonId(LESSONS[0].id) === null);
  assert(prevLessonId("no-such-lesson") === null);
});

// The scale line for one finger: the finger's number and letter keys in
// keyboard order (the ANSI rows run number row → QWERTY → home → bottom),
// joined without spaces and repeated. Punctuation and symbol keys are
// excluded — the scales drill numbers and letters only.
function scaleLine(finger: Finger, method: FingerMethod, repeats: number): string {
  const group = ANSI.rows
    .flat()
    .filter((k) => k.code.startsWith("Digit") || k.code.startsWith("Key"))
    .filter((k) => fingerForCode(k.code, method) === finger)
    .map((k) => k.label.toLowerCase())
    .join("");
  return Array(repeats).fill(group).join(" ");
}

const FINGERS_LEFT_TO_RIGHT: Finger[] = [
  "LP",
  "LR",
  "LM",
  "LI",
  "RI",
  "RM",
  "RR",
  "RP",
];

function assertScaleLesson(id: string, method: FingerMethod): void {
  const lesson = LESSONS.find((l) => l.id === id);
  assert(lesson !== undefined, `${id} is in the catalog`);
  assert(lesson.category === "scales", `${id} has the scales category`);
  const lines = lesson.text.split("\n");
  assert(
    lines.length === FINGERS_LEFT_TO_RIGHT.length,
    `${id} has one line per finger, got ${lines.length} lines`,
  );
  for (let i = 0; i < lines.length; i++) {
    const finger = FINGERS_LEFT_TO_RIGHT[i];
    const expected = scaleLine(finger, method, 2);
    assert(
      lines[i] === expected,
      `${id} line ${i} (${finger}) should be ${JSON.stringify(expected)}, got ${
        JSON.stringify(lines[i])
      }`,
    );
    for (const char of lines[i].replaceAll(" ", "")) {
      const mapped = charToKey(char);
      assert(mapped !== null, `${id}: character ${char} is typeable`);
      assert(
        fingerForCode(mapped.code, method) === finger,
        `${id}: character ${char} is typed by ${finger} under ${method}`,
      );
    }
  }
}

Deno.test("scales-regular walks every finger's characters, left pinky to right pinky", () => {
  assertScaleLesson("scales-regular", "regular");
});

Deno.test("scales-alternative walks every finger's characters, left pinky to right pinky", () => {
  assertScaleLesson("scales-alternative", "alternative");
});

Deno.test("scales-mozey walks every finger's characters, left pinky to right pinky", () => {
  assertScaleLesson("scales-mozey", "mozey");
});
