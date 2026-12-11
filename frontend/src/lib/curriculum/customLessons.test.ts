import { normalizeLessonText, mergeLessons } from "./customLessons.ts";
import type { Lesson } from "../exercise/lesson.ts";

function assert(cond: boolean, msg?: string): asserts cond {
  if (!cond) throw new Error(msg ?? "assertion failed");
}

Deno.test("normalizeLessonText converts CRLF and CR to LF", () => {
  assert(normalizeLessonText("a\r\nb\rc\nd") === "a\nb\nc\nd");
});

Deno.test("normalizeLessonText collapses runs of spaces and tabs to one space", () => {
  assert(normalizeLessonText("a  b\t\t\tc   d") === "a b c d");
});

Deno.test("normalizeLessonText removes whitespace adjacent to newlines", () => {
  assert(normalizeLessonText("a \n b\t\n\tc\n  d   ") === "a\nb\nc\nd");
});

Deno.test("normalizeLessonText preserves newline characters and consecutive newlines", () => {
  assert(normalizeLessonText("para one \n\n \npara two") === "para one\n\npara two");
});

Deno.test("normalizeLessonText trims the ends", () => {
  assert(normalizeLessonText("  hello  ") === "hello");
  assert(normalizeLessonText("\n\nhello\n\n") === "hello");
});

Deno.test("normalizeLessonText keeps interior single spaces intact", () => {
  assert(normalizeLessonText("the quick brown fox") === "the quick brown fox");
});

Deno.test("normalizeLessonText maps empty or whitespace-only text to empty string", () => {
  assert(normalizeLessonText("") === "");
  assert(normalizeLessonText("   \t \n \r\n  ") === "");
});

Deno.test("mergeLessons puts custom lessons first, most recently added on top, then builtins in order", () => {
  const builtin: Lesson[] = [
    { id: "home-fj", title: "Home row — f and j", text: "fff jjj", category: "home-row" },
    { id: "home-dk", title: "Home row — d and k", text: "ddd kkk", category: "home-row" },
  ];
  // In the order the store returns them: created_at ascending.
  const custom = [
    {
      id: "custom-aa",
      title: "My first",
      text: "line one\nline two",
      createdAt: 1,
      updatedAt: 1,
    },
    {
      id: "custom-bb",
      title: "My second",
      text: "other",
      createdAt: 2,
      updatedAt: 2,
    },
    {
      id: "custom-cc",
      title: "My third",
      text: "third",
      createdAt: 3,
      updatedAt: 3,
    },
  ];

  const merged = mergeLessons(builtin, custom);
  assert(merged.length === 5);
  assert(merged[0].id === "custom-cc");
  assert(merged[0].category === "custom");
  assert(merged[1].id === "custom-bb");
  assert(merged[1].title === "My second");
  assert(merged[1].text === "other");
  assert(merged[1].category === "custom");
  assert(merged[2].id === "custom-aa");
  assert(merged[2].text === "line one\nline two");
  assert(merged[2].category === "custom");
  assert(merged[3] === builtin[0]);
  assert(merged[4] === builtin[1]);
});

Deno.test("mergeLessons returns builtins in order when there are no custom lessons", () => {
  const builtin: Lesson[] = [
    { id: "home-fj", title: "Home row — f and j", text: "fff jjj", category: "home-row" },
  ];
  const merged = mergeLessons(builtin, []);
  assert(merged.length === 1);
  assert(merged[0] === builtin[0]);
});
