/**
 * Unit-grid geometry for physical keyboard layouts.
 *
 * All coordinates are expressed in key units (1u = one alphanumeric key);
 * converting units to pixels is the view's responsibility.
 */
import type { Key, PhysicalLayout, Row } from "./layout.ts";

export interface KeyPosition {
  key: Key;
  /** Left edge of the key in key units (stagger already applied). */
  x: number;
  /** Width of the key in key units. */
  w: number;
}

/**
 * Left-edge stagger offset (in key units) per row index. Row 0 (the number
 * row) has no stagger; subsequent rows are offset further right to model the
 * physical slant of ANSI keys.
 */
export type StaggerMap = Readonly<Record<number, number>>;

export const DEFAULT_ANSI_STAGGER: StaggerMap = {
  0: 0,
  1: 0.25,
  2: 0.5,
  3: 0.75,
  4: 1.25,
};

/**
 * Compute the x coordinate (in key units) of each key in a row by
 * accumulating key widths, starting at `stagger`.
 */
export function rowPositions(row: Row, stagger = 0): KeyPosition[] {
  const positions: KeyPosition[] = [];
  let x = stagger;
  for (const key of row) {
    positions.push({ key, x, w: key.w });
    x += key.w;
  }
  return positions;
}

/**
 * Compute key positions for every row of a layout, applying the stagger for
 * each row index from `stagger` (falling back to 0 when a row has no entry).
 */
export function layoutPositions(
  layout: PhysicalLayout,
  stagger: StaggerMap = DEFAULT_ANSI_STAGGER,
): KeyPosition[][] {
  return layout.rows.map((row, index) => rowPositions(row, stagger[index] ?? 0));
}
