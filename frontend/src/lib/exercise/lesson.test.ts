import { DEMO_LESSON, type Lesson } from "./lesson.ts";

function assert(cond: boolean, msg?: string): asserts cond {
  if (!cond) throw new Error(msg ?? "assertion failed");
}

function assertLessonShape(lesson: Lesson): void {
  assert(lesson.id.length > 0, "id is non-empty");
  assert(lesson.title.length > 0, "title is non-empty");
  assert(lesson.text.length > 0, "text is non-empty");
}

Deno.test("DEMO_LESSON has a non-empty id, title, and text", () => {
  assertLessonShape(DEMO_LESSON);
});

Deno.test("DEMO_LESSON text length is greater than zero", () => {
  assert(DEMO_LESSON.text.length > 0);
});
