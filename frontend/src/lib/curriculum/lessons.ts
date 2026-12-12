import type { Lesson } from "../exercise/lesson.ts";

/**
 * The lesson catalog, in teaching order: home row, top row, bottom row,
 * numbers, words, mixed, sentences, scales. Array order is the progression;
 * there is no separate `order` field.
 *
 * Drill and word lessons are hand-written (short common-word lists are
 * uncopyrightable facts). The `sentences` lesson quotes public-domain
 * literature via Project Gutenberg:
 *
 * - "It was the best of times, it was the worst of times." — Charles Dickens,
 *   A Tale of Two Cities (1859).
 * - "It is a truth universally acknowledged, ..." — Jane Austen, Pride and
 *   Prejudice (1813).
 *
 * The scale lessons walk every finger's number and letter keys from the left
 * pinky to the right pinky, one line per finger, each finger's characters
 * joined without spaces. Punctuation and symbols are deliberately left out:
 * their placement varies too much between QWERTY keyboards, so users figure
 * those out on their own keyboard. The texts mirror the finger tables in
 * `lib/keyboard/` — regular from `layout.ts`, alternative from the override in
 * `fingers.ts`, Mozey from the Mozey override in `fingers.ts` — so the
 * on-screen keyboard's zone highlight always agrees with
 * the line being typed; `curriculum.test.ts` derives the expected lines from
 * those tables.
 */
export const LESSONS: Lesson[] = [
  {
    id: "home-fj",
    title: "Home row — f and j",
    text: "fff jjj fjf jfj fjfj jfjf fjjj jjjf fjfj jffj",
    category: "home-row",
  },
  {
    id: "home-dk",
    title: "Home row — d and k",
    text: "ddd kkk dkd kdk dkkd kddk dkdk kdkd dad sad ask",
    category: "home-row",
  },
  {
    id: "home-sl",
    title: "Home row — s and l",
    text: "sss lll sls lsl sll lss slsl lsls lass alas salad",
    category: "home-row",
  },
  {
    id: "home-all",
    title: "Home row — all fingers",
    text: "asdf jkl; asdf jkl; dad sad lad ask fall flask salad glass alas lass",
    category: "home-row",
  },
  {
    id: "top-reach",
    title: "Top row — reach",
    text: "qwerty uiop qwe rty uio we you our out toy try pot wet quit type rep",
    category: "top-row",
  },
  {
    id: "top-words",
    title: "Top row words",
    text: "type quiet trip port rope tire wire your tour output repertoire",
    category: "top-row",
  },
  {
    id: "bottom-reach",
    title: "Bottom row — reach",
    text: "zxc vbn mnb zxcv bnm zxcvbn zip cab van ban cob bin nap map",
    category: "bottom-row",
  },
  {
    id: "bottom-words",
    title: "Bottom row words",
    text: "zip cab van ban cob bin nap map zoom game name come some",
    category: "bottom-row",
  },
  {
    id: "numbers",
    title: "Numbers row",
    text: "1234 5678 90 12345 67890 12 34 56 78 90 1024 2048 3.14 42 100",
    category: "numbers",
  },
  {
    id: "common-words",
    title: "Common words",
    text: "the sun is up and the day is hot we can run to the park and sit in the sun for a bit",
    category: "words",
  },
  {
    id: "pangrams",
    title: "Pangrams",
    text: "the quick brown fox jumps over the lazy dog. pack my box with five dozen liquor jugs. sphinx of black quartz judge my vow.",
    category: "mixed",
  },
  {
    id: "sentences",
    title: "Sentences",
    text: "It was the best of times, it was the worst of times. It is a truth universally acknowledged, that a single man in possession of a good fortune, must be in want of a wife.",
    category: "sentences",
  },
  {
    id: "scales-regular",
    title: "Scales — regular positioning",
    text: "1qaz 1qaz\n2wsx 2wsx\n3edc 3edc\n45rtfgvb 45rtfgvb\n67yuhjnm 67yuhjnm\n8ik 8ik\n9ol 9ol\n0p 0p",
    category: "scales",
  },
  {
    id: "scales-alternative",
    title: "Scales — alternative positioning",
    text: "12qwasz 12qwasz\n3edx 3edx\n45rtfgc 45rtfgc\n6vb 6vb\nnm nm\n78yuhj 78yuhj\n9ik 9ik\n0opl 0opl",
    category: "scales",
  },
  {
    id: "scales-mozey",
    title: "Scales — Mozey positioning",
    text: "12qwasz 12qwasz\n3edx 3edx\n45rtfc 45rtfc\ngvb gvb\n6yhn 6yhn\n7ujm 7ujm\n89ik 89ik\n0opl 0opl",
    category: "scales",
  },
];

export const DEFAULT_LESSON: Lesson = LESSONS[0];

export function nextLessonId(id: string): string | null {
  const i = LESSONS.findIndex((l) => l.id === id);
  if (i === -1 || i === LESSONS.length - 1) return null;
  return LESSONS[i + 1].id;
}

export function prevLessonId(id: string): string | null {
  const i = LESSONS.findIndex((l) => l.id === id);
  if (i <= 0) return null;
  return LESSONS[i - 1].id;
}
