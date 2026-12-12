/**
 * Chart geometry for the Stats progress graph.
 *
 * Pure functions only: scales, SVG polyline paths, and axis ticks are computed
 * from the recorded results; `ProgressChart.svelte` only renders what these
 * helpers derive.
 */

export interface ChartResult {
  /** Run completion time, Unix milliseconds. */
  completedAt: number;
  wpm: number;
  accuracyPct: number;
  lessonId: string;
}

export interface Margin {
  top: number;
  right: number;
  bottom: number;
  left: number;
}

export interface ChartPoint {
  x: number;
  yWpm: number;
  yAcc: number;
  result: ChartResult;
}

export interface Tick {
  value: number;
  px: number;
  label: string;
}

export interface ChartGeometry {
  xScale: (t: number) => number;
  yWpm: (v: number) => number;
  yAcc: (v: number) => number;
  /** SVG polyline `points` string, one "x,y" pair per result, in input order. */
  wpmPath: string;
  accPath: string;
  xTicks: Tick[];
  wpmTicks: Tick[];
  accTicks: Tick[];
  points: ChartPoint[];
}

export const DEFAULT_MARGIN: Margin = {
  top: 10,
  right: 40,
  bottom: 24,
  left: 40,
};

// Padding around a single run (or a flat time domain): one minute, so the
// lone point is centered rather than sitting on an axis.
const FLAT_DOMAIN_PAD_MS = 60_000;

function niceCeil(v: number): number {
  if (v <= 50) return Math.ceil(v / 5) * 5;
  if (v <= 100) return Math.ceil(v / 10) * 10;
  if (v <= 250) return Math.ceil(v / 25) * 25;
  return Math.ceil(v / 50) * 50;
}

/** Smallest "nice" step (1/2/5 × 10^k) yielding about targetTicks ticks. */
function niceStep(range: number, targetTicks: number): number {
  if (range <= 0) return 1;
  const raw = range / targetTicks;
  const magnitude = Math.pow(10, Math.floor(Math.log10(raw)));
  for (const m of [1, 2, 5, 10]) {
    if (magnitude * m >= raw) return magnitude * m;
  }
  return magnitude * 10;
}

function linearScale(domainMin: number, domainMax: number, rangeMin: number, rangeMax: number) {
  const domainSpan = domainMax - domainMin;
  const rangeSpan = rangeMax - rangeMin;
  return (v: number) => rangeMin + ((v - domainMin) / domainSpan) * rangeSpan;
}

export function computeChartGeometry(
  results: ChartResult[],
  width: number,
  height: number,
  margin: Margin = DEFAULT_MARGIN,
): ChartGeometry | null {
  if (results.length === 0) return null;

  const left = margin.left;
  const right = width - margin.right;
  const top = margin.top;
  const bottom = height - margin.bottom;

  const times = results.map((r) => r.completedAt);
  const minTime = Math.min(...times);
  const maxTime = Math.max(...times);
  const span = maxTime - minTime;
  const pad = span > 0 ? span * 0.05 : FLAT_DOMAIN_PAD_MS;
  const xScale = linearScale(minTime - pad, maxTime + pad, left, right);

  const maxWpm = Math.max(...results.map((r) => r.wpm));
  const wpmMax = Math.max(niceCeil(maxWpm), 10);
  const yWpm = linearScale(0, wpmMax, bottom, top);
  const yAcc = linearScale(0, 100, bottom, top);

  const points = results.map((r) => ({
    x: xScale(r.completedAt),
    yWpm: yWpm(r.wpm),
    yAcc: yAcc(r.accuracyPct),
    result: r,
  }));

  const toPath = (yOf: (p: ChartPoint) => number) =>
    points.map((p) => `${p.x},${yOf(p)}`).join(" ");

  // Time labels: clock times when every run happened on the same day
  // (a single practice session), dates otherwise.
  const sameDay = new Date(minTime).toDateString() === new Date(maxTime).toDateString();

  const xTicks: Tick[] = [];
  const xStep = niceStep(maxTime - minTime + 2 * pad, 4);
  for (let t = Math.ceil((minTime - pad) / xStep) * xStep; t <= maxTime + pad; t += xStep) {
    xTicks.push({
      value: t,
      px: xScale(t),
      label: sameDay
        ? new Date(t).toLocaleTimeString()
        : new Date(t).toLocaleDateString(),
    });
  }

  const wpmTicks: Tick[] = [];
  const wpmStep = niceStep(wpmMax, 4);
  for (let v = 0; v <= wpmMax; v += wpmStep) {
    wpmTicks.push({ value: v, px: yWpm(v), label: String(v) });
  }

  const accTicks: Tick[] = [];
  const accStep = niceStep(100, 4);
  for (let v = 0; v <= 100; v += accStep) {
    accTicks.push({ value: v, px: yAcc(v), label: `${v}%` });
  }

  return {
    xScale,
    yWpm,
    yAcc,
    wpmPath: toPath((p) => p.yWpm),
    accPath: toPath((p) => p.yAcc),
    xTicks,
    wpmTicks,
    accTicks,
    points,
  };
}

/** The point whose x is closest to pxX, or null when there is no geometry. */
export function nearestPoint(geometry: ChartGeometry | null, pxX: number): ChartPoint | null {
  if (!geometry || geometry.points.length === 0) return null;
  let best = geometry.points[0];
  for (const p of geometry.points) {
    if (Math.abs(p.x - pxX) < Math.abs(best.x - pxX)) best = p;
  }
  return best;
}
