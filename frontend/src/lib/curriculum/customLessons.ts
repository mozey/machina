import type { Lesson } from "../exercise/lesson.ts";

/**
 * CustomLesson mirrors the Go model (bindings/machina CustomLesson) as a plain
 * interface instead of importing the generated class, whose module pulls in
 * the Wails runtime — the pure helpers here must stay backend-independent.
 */
export interface CustomLesson {
  id: string;
  title: string;
  text: string;
  createdAt: number;
  updatedAt: number;
}

/**
 * Normalizes raw lesson text for storage and typing:
 *
 * - CRLF and CR become LF (Windows/macOS classic line endings);
 * - runs of spaces and tabs collapse to a single space (the exercise is a
 *   typing drill, not layout);
 * - whitespace adjacent to a newline is removed (a newline is the break);
 * - consecutive newlines are kept, so blank-line paragraph breaks survive;
 * - the ends are trimmed.
 */
export function normalizeLessonText(raw: string): string {
  const lines = raw
    .replace(/\r\n?/g, "\n")
    .split("\n")
    .map((line) => line.replace(/[ \t]+/g, " ").trim());
  return lines
    .join("\n")
    // Collapse the blank lines the per-line trim just produced back to the
    // blank-line breaks that were actually in the input.
    .replace(/\n{3,}/g, "\n\n")
    .trim();
}

/**
 * Builds the full lesson list: the user's custom lessons first (most recently
 * added on top), then the built-in catalog (teaching order). Customs are
 * mapped to Lesson objects with the "custom" category.
 */
export function mergeLessons(builtin: Lesson[], custom: CustomLesson[]): Lesson[] {
  const mapped = [...custom]
    .sort((a, b) => b.createdAt - a.createdAt)
    .map((c) => ({
      id: c.id,
      title: c.title,
      text: c.text,
      category: "custom" as const,
    }));
  return [...mapped, ...builtin];
}
