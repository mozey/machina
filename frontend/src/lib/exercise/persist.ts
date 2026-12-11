/**
 * Serialization of the in-progress exercise state for the `settings` table.
 *
 * One slot (`exercise_state`) holds the typed characters — including errors —
 * of whichever lesson's run is in progress. An empty typed array is serialized
 * too: that is how a clicked Restart cancels the saved progress (SetSetting is
 * upsert-only, so there is no delete).
 *
 * Parsing validates against the lesson catalog and the lesson's text length;
 * anything out of range or wrong-shaped is discarded (null) so a stale or
 * corrupt value simply starts the exercise fresh.
 */

import type { TypedChar } from "./engine.ts";
import type { Lesson } from "./lesson.ts";

export interface PersistedExerciseState {
  lessonId: string;
  typed: TypedChar[];
}

export function serializeExerciseState(
  lessonId: string,
  typed: readonly TypedChar[],
): string {
  return JSON.stringify({ lessonId, typed: [...typed] });
}

function isTypedChar(value: unknown): value is TypedChar {
  if (typeof value !== "object" || value === null) return false;
  const entry = value as Record<string, unknown>;
  return typeof entry.char === "string" && typeof entry.correct === "boolean";
}

export function parseExerciseState(
  value: string | undefined,
  lessons: readonly Lesson[],
): PersistedExerciseState | null {
  if (value === undefined) return null;

  let parsed: unknown;
  try {
    parsed = JSON.parse(value);
  } catch {
    return null;
  }
  if (typeof parsed !== "object" || parsed === null) return null;

  const { lessonId, typed } = parsed as Record<string, unknown>;
  if (typeof lessonId !== "string" || !Array.isArray(typed)) return null;

  const lesson = lessons.find((l) => l.id === lessonId);
  if (!lesson) return null;

  // Only unfinished runs resume: an empty array is "no state", and a
  // completed run (length === target) must not be restored — that also
  // prevents re-recording a duplicate result after relaunch.
  if (typed.length === 0 || typed.length >= lesson.text.length) return null;
  if (!typed.every(isTypedChar)) return null;

  return { lessonId, typed: typed.map((entry) => ({ ...entry })) };
}
