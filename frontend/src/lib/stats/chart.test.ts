import {
  computeChartGeometry,
  nearestPoint,
  type ChartResult,
} from "./chart.ts";

function assert(cond: boolean, msg?: string): asserts cond {
  if (!cond) throw new Error(msg ?? "assertion failed");
}

function assertEquals(actual: unknown, expected: unknown, msg?: string): void {
  if (actual !== expected) {
    throw new Error(
      `${msg ?? "assertEquals failed"}\n  expected: ${expected}\n  actual:   ${actual}`,
    );
  }
}

function result(
  completedAt: number,
  wpm: number,
  accuracyPct = 100,
  lessonId = "lesson-1",
): ChartResult {
  return { completedAt, wpm, accuracyPct, lessonId };
}

// Fixed plot area: 640×320 with the default margin
// { top: 10, right: 40, bottom: 24, left: 40 }.
const W = 640;
const H = 320;
const PLOT = {
  left: 40,
  right: W - 40,
  top: 10,
  bottom: H - 24,
};

Deno.test("returns null for an empty result list", () => {
  assertEquals(computeChartGeometry([], W, H), null);
});

Deno.test("centers a single result on the x axis", () => {
  const geo = computeChartGeometry([result(1000, 30)], W, H);
  assert(geo !== null);
  assertEquals(geo.points.length, 1);
  assertEquals(geo.xScale(1000), (PLOT.left + PLOT.right) / 2);
  // Degenerate paths: a single coordinate pair each.
  assert(!geo.wpmPath.includes(" "), "wpmPath should have one pair");
  assert(!geo.accPath.includes(" "), "accPath should have one pair");
});

Deno.test("wpm scale is anchored at 0 and tops out at the data max", () => {
  const geo = computeChartGeometry(
    [result(0, 20), result(1000, 80)],
    W,
    H,
  );
  assert(geo !== null);
  // 0 maps to the plot-area bottom...
  assertEquals(geo.yWpm(0), PLOT.bottom);
  // ...and the data max maps to the plot-area top (the domain ceiling is the
  // data max rounded up to a nice step, and 80 is already nice).
  assertEquals(geo.yWpm(80), PLOT.top);
});

Deno.test("accuracy scale is fixed at 0-100 regardless of data", () => {
  const geo = computeChartGeometry(
    [result(0, 40, 55), result(1000, 60, 65)],
    W,
    H,
  );
  assert(geo !== null);
  assertEquals(geo.yAcc(0), PLOT.bottom);
  assertEquals(geo.yAcc(100), PLOT.top);
});

Deno.test("x scale is monotonic in time", () => {
  const geo = computeChartGeometry(
    [result(0, 30), result(1000, 40), result(2000, 50)],
    W,
    H,
  );
  assert(geo !== null);
  const [a, b, c] = geo.points.map((p) => p.x);
  assert(a < b && b < c, `x not monotonic: ${a}, ${b}, ${c}`);
});

Deno.test("paths contain one coordinate pair per result in input order", () => {
  const results = [result(0, 30, 90), result(1000, 45, 95), result(2000, 60, 97)];
  const geo = computeChartGeometry(results, W, H);
  assert(geo !== null);

  const wpmPairs = geo.wpmPath.split(" ");
  assertEquals(wpmPairs.length, 3, "wpmPath pair count");
  const accPairs = geo.accPath.split(" ");
  assertEquals(accPairs.length, 3, "accPath pair count");

  // Coordinates match the scales and stay inside the plot area.
  results.forEach((r, i) => {
    const [wx, wy] = wpmPairs[i].split(",").map(Number);
    assertEquals(wx, geo.xScale(r.completedAt), `wpmPath x ${i}`);
    assertEquals(wy, geo.yWpm(r.wpm), `wpmPath y ${i}`);
    assert(wx >= PLOT.left && wx <= PLOT.right, `wpmPath x ${i} in plot`);
    assert(wy >= PLOT.top && wy <= PLOT.bottom, `wpmPath y ${i} in plot`);

    const [ax, ay] = accPairs[i].split(",").map(Number);
    assertEquals(ax, geo.xScale(r.completedAt), `accPath x ${i}`);
    assertEquals(ay, geo.yAcc(r.accuracyPct), `accPath y ${i}`);
  });
});

Deno.test("wpm ticks are nice round numbers within the domain", () => {
  const geo = computeChartGeometry(
    [result(0, 23), result(1000, 77)],
    W,
    H,
  );
  assert(geo !== null);
  assert(geo.wpmTicks.length >= 2, "expected several wpm ticks");
  for (const tick of geo.wpmTicks) {
    assertEquals(tick.value % 10, 0, `tick ${tick.value} not a multiple of 10`);
    assert(tick.value >= 0 && tick.value <= 80, `tick ${tick.value} out of domain`);
  }
});

Deno.test("accuracy ticks include 0 and 100", () => {
  const geo = computeChartGeometry([result(0, 30, 50)], W, H);
  assert(geo !== null);
  const values = geo.accTicks.map((t) => t.value);
  assert(values.includes(0), "accuracy ticks missing 0");
  assert(values.includes(100), "accuracy ticks missing 100");
});

Deno.test("x ticks have non-empty labels", () => {
  const geo = computeChartGeometry(
    [result(0, 30), result(1000, 40)],
    W,
    H,
  );
  assert(geo !== null);
  assert(geo.xTicks.length >= 2, "expected several x ticks");
  for (const tick of geo.xTicks) {
    assert(tick.label.length > 0, "x tick label is empty");
  }
});

Deno.test("nearestPoint returns the closest point by x", () => {
  const geo = computeChartGeometry(
    [result(0, 30), result(1000, 40), result(2000, 50)],
    W,
    H,
  );
  assert(geo !== null);
  const xs = geo.points.map((p) => p.x);
  // Halfway between the first two points snaps to the nearer one.
  const mid = (xs[0] + xs[1]) / 2;
  const near = nearestPoint(geo, mid + 0.1);
  assert(near !== null);
  assertEquals(near.result.wpm, 40);
  assertEquals(nearestPoint(geo, xs[0] - 5)?.result.wpm, 30);
});

Deno.test("nearestPoint returns null on an empty geometry", () => {
  assertEquals(nearestPoint(null, 100), null);
});
