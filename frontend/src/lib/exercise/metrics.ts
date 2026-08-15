/**
 * Metrics computed from an exercise snapshot.
 *
 * Pure functions only; `ExerciseSnapshot` carries the times and typed array so
 * metrics can always be recomputed (never incrementally maintained).
 */

import type { ExerciseSnapshot } from "./engine.ts";

export interface ExerciseMetrics {
  correctCount: number;
  errorCount: number;
  totalCount: number;
  accuracyPct: number;
  wpm: number;
  elapsedMs: number;
}

function round1(value: number): number {
  return Math.round(value * 10) / 10;
}

export function computeMetrics(snapshot: ExerciseSnapshot): ExerciseMetrics {
  let correctCount = 0;
  let errorCount = 0;

  for (const entry of snapshot.typed) {
    if (entry.correct) correctCount += 1;
    else errorCount += 1;
  }

  const totalCount = snapshot.typed.length;
  const accuracyPct =
    totalCount === 0 ? 100 : round1((correctCount / totalCount) * 100);
  const elapsedMs =
    snapshot.startTime !== null && snapshot.endTime !== null
      ? snapshot.endTime - snapshot.startTime
      : 0;

  const minutes = elapsedMs / 60000;
  const wpm =
    minutes <= 0
      ? 0
      : Math.max(0, Math.round((correctCount - errorCount) / 5 / minutes));

  return {
    correctCount,
    errorCount,
    totalCount,
    accuracyPct,
    wpm,
    elapsedMs,
  };
}
