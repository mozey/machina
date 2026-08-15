import { createKeyboardState } from "./state.ts";

function assert(cond: boolean, msg?: string): asserts cond {
  if (!cond) throw new Error(msg ?? "assertion failed");
}

Deno.test("down records a key and isPressed reflects it", () => {
  const state = createKeyboardState();
  state.down("KeyA");
  assert(state.isPressed("KeyA"));
  assert(!state.isPressed("KeyB"));
});

Deno.test("down is idempotent", () => {
  const state = createKeyboardState();
  state.down("KeyA");
  state.down("KeyA");
  assert(state.isPressed("KeyA"));
  assert(state.pressedCodes().length === 1);
});

Deno.test("up removes a key", () => {
  const state = createKeyboardState();
  state.down("KeyA");
  state.up("KeyA");
  assert(!state.isPressed("KeyA"));
});

Deno.test("clear empties all keys", () => {
  const state = createKeyboardState();
  state.down("KeyA");
  state.down("Space");
  state.clear();
  assert(state.pressedCodes().length === 0);
  assert(!state.isPressed("KeyA"));
});
