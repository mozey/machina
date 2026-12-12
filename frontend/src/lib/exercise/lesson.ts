/**
 * Lesson model.
 *
 * The engine only consumes `lesson.text`, so the rest of this type is free to
 * grow (prerequisites, fingerFocus, ...) as future features without reworking
 * the exercise loop. The lesson catalog lives in `lib/curriculum/`.
 */
export type LessonCategory =
  | "home-row"
  | "top-row"
  | "bottom-row"
  | "numbers"
  | "words"
  | "mixed"
  | "sentences"
  | "scales"
  | "custom";

export interface Lesson {
  id: string;
  title: string;
  text: string;
  category: LessonCategory;
}

