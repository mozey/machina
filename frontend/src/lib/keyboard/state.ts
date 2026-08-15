/**
 * Framework-agnostic pressed-key state.
 *
 * The set stores `KeyboardEvent.code` values (physical key identity), never
 * `event.key` (logical character). Mutations are idempotent: pressing an
 * already-pressed key is a no-op, so key auto-repeat cannot corrupt the set.
 */
export interface KeyboardState {
  down(code: string): void;
  up(code: string): void;
  clear(): void;
  isPressed(code: string): boolean;
  /** Snapshot of currently pressed codes, in insertion order. */
  pressedCodes(): readonly string[];
}

export function createKeyboardState(): KeyboardState {
  const pressed = new Set<string>();

  return {
    down(code) {
      pressed.add(code);
    },
    up(code) {
      pressed.delete(code);
    },
    clear() {
      pressed.clear();
    },
    isPressed(code) {
      return pressed.has(code);
    },
    pressedCodes() {
      return [...pressed];
    },
  };
}
