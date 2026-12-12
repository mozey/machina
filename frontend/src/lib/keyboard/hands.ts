/**
 * Stylized wireframe-hand geometry for the on-screen keyboard hints.
 *
 * Each hand is drawn in a local 128×236 coordinate box (y down), fingers
 * pointing up and a forearm extending below the wrist, outwards as it goes
 * down (the elbow sits outside the keyboard's width). The geometry depends on
 * the finger method:
 *
 * - `"regular"`: the hand is upright, so the forearm kinks away from the hand
 *   axis at the wrist — the bent wrist regular positioning demands.
 * - `"alternative"` / `"mozey"`: the hand is tilted inwards by the same angle
 *   as the forearm (`handTilt`), so hand and forearm form one straight line —
 *   the straight wrist that makes those methods ergonomic.
 *
 * The tilt is baked into the hand paths (rotated around the wrist), so the
 * renderer just places `HANDS[method][side]` without any rotation of its own.
 *
 * The hand is deliberately stylized but shaped naturally: tapered fingers of
 * different lengths on a knuckle arc, a palm that tapers to the wrist, and a
 * thumb angling up and out from the side of the palm. Every appendage —
 * finger, thumb, forearm — is clipped to the palm outline: its two side lines
 * start exactly where they meet the palm's edge, so no lines cross each other
 * (`palmOutline` exposes the sampled outline for tests).
 *
 * Pure, framework-free data; `Keyboard.svelte` renders what this exports.
 */

import type { Finger } from "./layout.ts";
import type { FingerMethod } from "./fingers.ts";

export interface Pt {
  x: number;
  y: number;
}

export interface HandGeometry {
  palm: string;
  /** SVG path per finger, keyed by the hand's own finger codes. */
  fingers: Partial<Record<Finger, string>>;
  /** Forearm below the wrist; never highlighted, same grey as the rest. */
  forearm: string;
}

/** Forearm angle from vertical, leaning outwards as it goes down. */
const FOREARM_ANGLE = 14;

/**
 * Inward hand tilt in degrees: upright for regular (bent wrist against the
 * forearm), aligned with the forearm for alternative and mozey.
 */
export function handTilt(method: FingerMethod): number {
  return method === "regular" ? 0 : FOREARM_ANGLE;
}

/** Round to one decimal to keep path strings compact. */
function n(value: number): number {
  return Math.round(value * 10) / 10;
}

interface Segment {
  c1: Pt;
  c2: Pt;
  to: Pt;
}

/** Local hand box width; mirroring maps x to W - x. */
const W = 128;
const H = 236;

/** Wrist center: the pivot the hand tilts around. */
const WRIST: Pt = { x: 60, y: 177 };

/** Rotate a point around the wrist; positive degrees tilt inwards (y-down). */
function rotatePt(p: Pt, deg: number): Pt {
  const rad = (deg * Math.PI) / 180;
  const dx = p.x - WRIST.x;
  const dy = p.y - WRIST.y;
  const cos = Math.cos(rad);
  const sin = Math.sin(rad);
  return {
    x: WRIST.x + dx * cos - dy * sin,
    y: WRIST.y + dx * sin + dy * cos,
  };
}

/** Cubic bezier chain of the left palm outline, running clockwise. */
const PALM_START: Pt = { x: 10, y: 108 };
const LEFT_PALM: Segment[] = [
  // Knuckle edge, arcing just under the finger bases.
  { c1: { x: 22, y: 100 }, c2: { x: 45, y: 94 }, to: { x: 70, y: 95 } },
  { c1: { x: 90, y: 96 }, c2: { x: 104, y: 102 }, to: { x: 110, y: 113 } },
  // Thumb-side bulge (thenar eminence) — kept modest, the thumb adds to it.
  { c1: { x: 114, y: 124 }, c2: { x: 114, y: 136 }, to: { x: 110, y: 148 } },
  // Curving in towards the wrist on the thumb side.
  { c1: { x: 105, y: 162 }, c2: { x: 97, y: 171 }, to: { x: 86, y: 176 } },
  // Wrist.
  { c1: { x: 66, y: 183 }, c2: { x: 46, y: 183 }, to: { x: 32, y: 179 } },
  // Bottom-left corner.
  { c1: { x: 20, y: 175 }, c2: { x: 13, y: 167 }, to: { x: 11, y: 152 } },
  // Left edge back up to the start, nearly straight below the pinky.
  { c1: { x: 9, y: 138 }, c2: { x: 9, y: 122 }, to: { x: 10, y: 108 } },
];

interface FingerSpec {
  finger: Finger;
  /** Base center (inside the palm; only defines the appendage axis). */
  base: Pt;
  baseRadius: number;
  /** Tip center and radius. */
  tip: Pt;
  tipRadius: number;
}

// Left hand, fingers up. Pinky leftmost; middle finger longest, then ring,
// index, pinky. Pinky and index splay slightly outwards. The thumb angles up
// and out from the side of the palm. Bases sit inside the palm; the side
// lines are clipped to the palm outline when the paths are built.
const LEFT_SPEC: FingerSpec[] = [
  { finger: "LP", base: { x: 17, y: 106 }, baseRadius: 9, tip: { x: 14, y: 56 }, tipRadius: 7 },
  { finger: "LR", base: { x: 44, y: 98 }, baseRadius: 10, tip: { x: 43, y: 20 }, tipRadius: 8 },
  { finger: "LM", base: { x: 71, y: 96 }, baseRadius: 10.5, tip: { x: 72, y: 12 }, tipRadius: 8.5 },
  { finger: "LI", base: { x: 97, y: 100 }, baseRadius: 10, tip: { x: 100, y: 30 }, tipRadius: 8 },
  { finger: "LT", base: { x: 98, y: 130 }, baseRadius: 14, tip: { x: 124, y: 112 }, tipRadius: 11 },
];

// Forearm band: from under the palm's wrist edge straight down-and-outwards
// at FOREARM_ANGLE, identical for every method (the hand does the tilting).
// Cut off flat at the end, like a sleeve — not pointed like the fingertips.
const FOREARM_LENGTH = 50;
const FOREARM_TOP: Pt = { x: WRIST.x, y: 174 };
const FOREARM_END: Pt = {
  x: WRIST.x - FOREARM_LENGTH * Math.sin((FOREARM_ANGLE * Math.PI) / 180),
  y: FOREARM_TOP.y + FOREARM_LENGTH * Math.cos((FOREARM_ANGLE * Math.PI) / 180),
};
const FOREARM_BASE_RADIUS = 23;
const FOREARM_TIP_RADIUS = 20;

/** Opposite-hand finger code, used when mirroring the left-hand spec. */
const MIRROR_FINGER: Record<Finger, Finger> = {
  LP: "RP",
  LR: "RR",
  LM: "RM",
  LI: "RI",
  LT: "RT",
  RP: "LP",
  RR: "LR",
  RM: "LM",
  RI: "LI",
  RT: "LT",
};

/** Transform a left-hand point: tilt around the wrist, then mirror. */
function makeTx(method: FingerMethod, mirror: boolean): (p: Pt) => Pt {
  const tilt = handTilt(method);
  return (p: Pt) => {
    const r = tilt ? rotatePt(p, tilt) : p;
    return { x: mirror ? W - r.x : r.x, y: r.y };
  };
}

const SAMPLES = 32;

function cubic(p0: Pt, c1: Pt, c2: Pt, p3: Pt, t: number): Pt {
  const mt = 1 - t;
  const a = mt * mt * mt;
  const b = 3 * mt * mt * t;
  const c = 3 * mt * t * t;
  const d = t * t * t;
  return {
    x: a * p0.x + b * c1.x + c * c2.x + d * p3.x,
    y: a * p0.y + b * c1.y + c * c2.y + d * p3.y,
  };
}

/** Sample the transformed palm outline into a closed polyline. */
function palmPolyline(tx: (p: Pt) => Pt): Pt[] {
  const poly: Pt[] = [];
  let prev = PALM_START;
  for (const seg of LEFT_PALM) {
    const p0 = tx(prev);
    const c1 = tx(seg.c1);
    const c2 = tx(seg.c2);
    const p3 = tx(seg.to);
    for (let i = 0; i < SAMPLES; i++) {
      poly.push(cubic(p0, c1, c2, p3, i / SAMPLES));
    }
    prev = seg.to;
  }
  poly.push(tx(prev));
  return poly;
}

/** Smallest parameter t along a→b where the segment crosses the polyline. */
function crossing(a: Pt, b: Pt, poly: Pt[]): number | null {
  let best: number | null = null;
  const d1x = b.x - a.x;
  const d1y = b.y - a.y;
  for (let i = 0; i < poly.length - 1; i++) {
    const c = poly[i];
    const d = poly[i + 1];
    const d2x = d.x - c.x;
    const d2y = d.y - c.y;
    const denom = d1x * d2y - d1y * d2x;
    if (denom === 0) continue;
    const t = ((c.x - a.x) * d2y - (c.y - a.y) * d2x) / denom;
    const u = ((c.x - a.x) * d1y - (c.y - a.y) * d1x) / denom;
    if (t >= 0 && t <= 1 && u >= 0 && u <= 1 && (best === null || t < best)) {
      best = t;
    }
  }
  return best;
}

function nearestOnPolyline(p: Pt, poly: Pt[]): Pt {
  let best = poly[0];
  let bestD = Infinity;
  for (const q of poly) {
    const d = (q.x - p.x) ** 2 + (q.y - p.y) ** 2;
    if (d < bestD) {
      bestD = d;
      best = q;
    }
  }
  return best;
}

/**
 * Tapered appendage (finger, thumb, or forearm) from a base center inside the
 * palm to a tip. The two side lines start exactly on the palm outline —
 * clipped where they cross it, or snapped to its nearest point when the line
 * runs alongside the edge (the pinky's outer side) — so no lines cross each
 * other. The tip ends in a rounded bezier cap (`"round"`, fingers and thumb)
 * or a straight cut (`"flat"`, the forearm's sleeve-like end).
 */
function appendage(
  base: Pt,
  tip: Pt,
  br: number,
  tr: number,
  poly: Pt[],
  cap: "round" | "flat" = "round",
): string {
  const len = Math.hypot(tip.x - base.x, tip.y - base.y);
  const ux = (tip.x - base.x) / len;
  const uy = (tip.y - base.y) / len;
  const nx = uy;
  const ny = -ux;
  const p = (v: Pt) => `${n(v.x)} ${n(v.y)}`;
  const side = (sign: 1 | -1): Pt => {
    const raw = { x: base.x + nx * br * sign, y: base.y + ny * br * sign };
    const end = { x: tip.x + nx * tr * sign, y: tip.y + ny * tr * sign };
    const t = crossing(raw, end, poly);
    if (t === null) return nearestOnPolyline(raw, poly);
    return { x: raw.x + (end.x - raw.x) * t, y: raw.y + (end.y - raw.y) * t };
  };
  const s1 = side(1);
  const s2 = side(-1);
  const t1 = { x: tip.x + nx * tr, y: tip.y + ny * tr };
  const t2 = { x: tip.x - nx * tr, y: tip.y - ny * tr };
  const capPart = cap === "round"
    ? `Q ${p({ x: tip.x + ux * tr * 2, y: tip.y + uy * tr * 2 })} ${p(t2)}`
    : `L ${p(t2)}`;
  return [
    `M ${p(s1)}`,
    `L ${p(t1)}`,
    capPart,
    `L ${p(s2)}`,
  ].join(" ");
}

function buildHand(method: FingerMethod, mirror: boolean): HandGeometry {
  const tx = makeTx(method, mirror);
  const poly = palmPolyline(tx);
  const fingers: Partial<Record<Finger, string>> = {};
  for (const { finger: code, base, baseRadius, tip, tipRadius } of LEFT_SPEC) {
    fingers[mirror ? MIRROR_FINGER[code] : code] = appendage(
      tx(base),
      tx(tip),
      baseRadius,
      tipRadius,
      poly,
    );
  }
  let palm = `M ${n(tx(PALM_START).x)} ${n(tx(PALM_START).y)}`;
  for (const seg of LEFT_PALM) {
    palm += ` C ${n(tx(seg.c1).x)} ${n(tx(seg.c1).y)} ${n(tx(seg.c2).x)} ${n(tx(seg.c2).y)} ${n(tx(seg.to).x)} ${n(tx(seg.to).y)}`;
  }
  palm += " Z";
  // The forearm never tilts with the hand — that's the whole point: it keeps
  // its fixed outwards angle while the hand aligns with it (alternative) or
  // kinks against it (regular). Mirror only; its clipped attachment points
  // still follow the rotated palm edge via the polyline.
  const mx = (p: Pt) => ({ x: mirror ? W - p.x : p.x, y: p.y });
  const forearm = appendage(
    mx(FOREARM_TOP),
    mx(FOREARM_END),
    FOREARM_BASE_RADIUS,
    FOREARM_TIP_RADIUS,
    poly,
    "flat",
  );
  return { palm, fingers, forearm };
}

export const HANDS: Record<FingerMethod, { left: HandGeometry; right: HandGeometry }> = {
  regular: { left: buildHand("regular", false), right: buildHand("regular", true) },
  alternative: {
    left: buildHand("alternative", false),
    right: buildHand("alternative", true),
  },
  mozey: { left: buildHand("mozey", false), right: buildHand("mozey", true) },
};

/** Sampled palm outline in final coordinates; exposed for tests. */
export function palmOutline(method: FingerMethod, side: "left" | "right"): Pt[] {
  return palmPolyline(makeTx(method, side === "right"));
}

/** Width and height of the local coordinate box a hand is drawn in. */
export const HAND_BOX = { width: W, height: H };
