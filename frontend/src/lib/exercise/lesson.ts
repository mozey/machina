/**
 * Lesson model and demo lesson data.
 *
 * The engine only consumes `lesson.text`, so the rest of this type is free to
 * grow (order, prerequisites, category, fingerFocus, ...) as a future
 * curriculum feature without reworking the exercise loop.
 */
export interface Lesson {
  id: string;
  title: string;
  text: string;
}

export const DEMO_LESSON: Lesson = {
  id: "demo",
  title: "Demo lesson",
  text: "the quick brown fox jumps over the lazy dog",
};
