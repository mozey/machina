import { HANDS, HAND_BOX, handTilt, palmOutline } from "./hands.ts";
import type { Finger } from "./layout.ts";
import type { FingerMethod } from "./fingers.ts";

function assertEquals<T>(actual: T, expected: T, msg?: string): void {
  if (JSON.stringify(actual) !== JSON.stringify(expected)) {
    throw new Error(
      `${msg ?? "assertEquals failed"}\n  expected: ${JSON.stringify(expected)}\n  actual:   ${JSON.stringify(actual)}`,
    );
  }
}

const LEFT_FINGERS: Finger[] = ["LP", "LR", "LM", "LI", "LT"];
const RIGHT_FINGERS: Finger[] = ["RI", "RM", "RR", "RP", "RT"];
const METHODS: FingerMethod[] = ["regular", "alternative", "mozey"];

Deno.test("handTilt: upright for regular, tilted inwards for alternative and mozey", () => {
  assertEquals(handTilt("regular"), 0);
  const alternative = handTilt("alternative");
  if (alternative <= 0) throw new Error("alternative should tilt inwards");
  assertEquals(handTilt("mozey"), alternative);
});

Deno.test("hands: every method has palm, forearm, and a path per finger", () => {
  for (const method of METHODS) {
    for (const [side, fingers] of [
      ["left", LEFT_FINGERS],
      ["right", RIGHT_FINGERS],
    ] as const) {
      const geometry = HANDS[method][side];
      if (!geometry.palm || !geometry.palm.startsWith("M")) {
        throw new Error(`${method} ${side} palm path missing or malformed`);
      }
      if (!geometry.forearm || !geometry.forearm.startsWith("M")) {
        throw new Error(`${method} ${side} forearm path missing or malformed`);
      }
      for (const finger of fingers) {
        const path = geometry.fingers[finger];
        if (!path || !path.startsWith("M")) {
          throw new Error(`${method} ${side} hand missing path for ${finger}`);
        }
      }
    }
  }
});

Deno.test("hands: finger codes are disjoint and cover all ten fingers", () => {
  const left = new Set(Object.keys(HANDS.regular.left.fingers));
  const right = new Set(Object.keys(HANDS.regular.right.fingers));
  for (const code of left) {
    if (right.has(code)) throw new Error(`finger ${code} in both hands`);
  }
  const all = [...LEFT_FINGERS, ...RIGHT_FINGERS];
  assertEquals(left.size + right.size, all.length);
  for (const code of all) {
    if (!left.has(code) && !right.has(code)) {
      throw new Error(`finger ${code} missing from both hands`);
    }
  }
});

Deno.test("hands: finger paths within a hand are unique", () => {
  for (const method of METHODS) {
    for (const geometry of [HANDS[method].left, HANDS[method].right]) {
      const paths = Object.values(geometry.fingers);
      const unique = new Set(paths);
      if (unique.size !== paths.length) {
        throw new Error("duplicate finger path within a hand");
      }
    }
  }
});

Deno.test("hands: alternative tilts the hand but keeps the forearm direction", () => {
  if (HANDS.regular.left.palm === HANDS.alternative.left.palm) {
    throw new Error("alternative should tilt the hand geometry");
  }
  // The forearm's direction is fixed (outwards as it goes down); only its
  // clipped attachment points follow the rotated palm edge. The flat cut-off
  // corners encode the direction, so they must be identical across methods.
  const corners = (d: string): number[] => {
    if (d.includes("Q")) {
      throw new Error("forearm cut-off should be straight, not a pointed cap");
    }
    const nums = d.match(/-?\d+(?:\.\d+)?/g) ?? [];
    if (nums.length !== 8) {
      throw new Error(`forearm path should have 8 coordinates, got ${nums.length}`);
    }
    return nums.slice(2, 6).map(Number);
  };
  assertEquals(
    corners(HANDS.regular.left.forearm),
    corners(HANDS.alternative.left.forearm),
  );
});

/** Minimum distance from a point to the sampled palm outline. */
function distToPolyline(
  p: { x: number; y: number },
  poly: { x: number; y: number }[],
): number {
  let best = Infinity;
  for (let i = 0; i < poly.length - 1; i++) {
    const a = poly[i];
    const b = poly[i + 1];
    const abx = b.x - a.x;
    const aby = b.y - a.y;
    const t = Math.max(
      0,
      Math.min(1, ((p.x - a.x) * abx + (p.y - a.y) * aby) / (abx * abx + aby * aby)),
    );
    const dx = p.x - (a.x + abx * t);
    const dy = p.y - (a.y + aby * t);
    best = Math.min(best, Math.hypot(dx, dy));
  }
  return best;
}

Deno.test("hands: finger, thumb, and forearm lines start on the palm outline", () => {
  for (const method of METHODS) {
    for (const side of ["left", "right"] as const) {
      const poly = palmOutline(method, side);
      const geometry = HANDS[method][side];
      const appendages = [
        ["forearm", geometry.forearm] as const,
        ...Object.entries(geometry.fingers).map(([f, d]) => [f, d!] as const),
      ];
      for (const [name, d] of appendages) {
        const m = /^M\s+(-?[\d.]+)\s+(-?[\d.]+)/.exec(d);
        if (!m) throw new Error(`${method} ${side} ${name}: no start point`);
        const p = { x: parseFloat(m[1]), y: parseFloat(m[2]) };
        const dist = distToPolyline(p, poly);
        if (dist > 0.5) {
          throw new Error(
            `${method} ${side} ${name} starts ${dist.toFixed(2)}px off the palm outline`,
          );
        }
      }
    }
  }
});

Deno.test("hands: box dimensions match the drawn geometry", () => {
  assertEquals(HAND_BOX.width, 128);
  assertEquals(HAND_BOX.height, 236);
});
