/**
 * Framework-agnostic exercise engine.
 *
 * The engine keeps an array of typed characters, one per target index, each
 * marked correct/incorrect. Insertion always advances the cursor (classic tutor
 * model); backspace pops the last entry so a corrected character is fully
 * forgiven. Metrics are recomputed from the array rather than maintained
 * incrementally, which is what makes backspace clean.
 *
 * `Date.now` is injected as `now` for deterministic tests.
 */

export type ExercisePhase = "ready" | "running" | "finished";

export interface TypedChar {
  char: string;
  correct: boolean;
}

export interface ExerciseSnapshot {
  phase: ExercisePhase;
  target: string;
  typed: readonly TypedChar[];
  index: number;
  startTime: number | null;
  endTime: number | null;
}

export interface Exercise {
  insert(char: string): void;
  backspace(): void;
  reset(): void;
  snapshot(): ExerciseSnapshot;
}

export function createExercise(
  target: string,
  now: () => number = Date.now,
  initial?: { typed: readonly TypedChar[] },
): Exercise {
  if (target.length === 0) {
    throw new Error("exercise target must not be empty");
  }

  // Restore support: seed an in-progress run from a persisted typed array.
  // The timer deliberately does not survive the restart — startTime stays null
  // until the first post-resume keystroke, so wall-clock time spent with the
  // app closed never pollutes the resumed run's metrics.
  if (initial && initial.typed.length >= target.length) {
    throw new Error("restored typed length must be shorter than the target");
  }

  let phase: ExercisePhase =
    initial && initial.typed.length > 0 ? "running" : "ready";
  let typed: TypedChar[] = initial ? [...initial.typed] : [];
  let startTime: number | null = null;
  let endTime: number | null = null;

  function snapshot(): ExerciseSnapshot {
    return {
      phase,
      target,
      typed: [...typed],
      index: typed.length,
      startTime,
      endTime,
    };
  }

  return {
    insert(char) {
      if (phase === "finished") return;

      if (startTime === null) {
        startTime = now();
        phase = "running";
      }

      typed.push({ char, correct: char === target[typed.length] });

      if (typed.length === target.length) {
        endTime = now();
        phase = "finished";
      }
    },

    backspace() {
      if (phase === "finished" || typed.length === 0) return;
      typed.pop();
    },

    reset() {
      phase = "ready";
      typed = [];
      startTime = null;
      endTime = null;
    },

    snapshot,
  };
}
