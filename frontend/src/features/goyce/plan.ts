import { EAST, NORTH, SOUTH, WEST } from './frame';

// Where the points of the map stand on a picture of it: the projection of the
// web maps, with the world 1 wide. No map library here.
export interface Point { lat: number; lon: number }
/** `scale`: pixels per world; x and y: the middle of the picture. */
export interface Plan { w: number; h: number; scale: number; x: number; y: number }

/** The lake with its shores: what the map opens on. */
export const HOME: [[number, number], [number, number]] = [[44.86, 40.05], [45.98, 40.69]];
export const PADDING = 12;
/** How close the map of one village is. */
export const CLOSE = 11;

export const across = (lon: number) => (lon + 180) / 360;
export const down = (lat: number) => (1 - Math.asinh(Math.tan((lat * Math.PI) / 180)) / Math.PI) / 2;
export const zoomOf = (p: Plan) => Math.log2(p.scale / 512);

/** Nothing outside the frame of the data is shown, as the live map does. */
function held(p: Plan): Plan {
  const [l, r, t, b] = [across(WEST), across(EAST), down(NORTH), down(SOUTH)];
  const scale = Math.max(p.scale, p.w / (r - l), p.h / (b - t));
  const inside = (v: number, from: number, to: number, half: number) => Math.min(Math.max(v, from + half), to - half);
  return { ...p, scale, x: inside(p.x, l, r, p.w / scale / 2), y: inside(p.y, t, b, p.h / scale / 2) };
}

/** The whole lake, or one village up close. */
export function planOf(w: number, h: number, focus?: Point): Plan {
  if (focus) return held({ w, h, scale: 512 * 2 ** CLOSE, x: across(focus.lon), y: down(focus.lat) });
  const [[west, south], [east, north]] = HOME;
  const [l, r, t, b] = [across(west), across(east), down(north), down(south)];
  return held({ w, h, scale: Math.min((w - PADDING * 2) / (r - l), (h - PADDING * 2) / (b - t)), x: (l + r) / 2, y: (t + b) / 2 });
}

export const centred = (p: Plan, at: Point): Plan => held({ ...p, x: across(at.lon), y: down(at.lat) });

export const spot = (p: Plan, at: Point) => ({ x: (across(at.lon) - p.x) * p.scale + p.w / 2, y: (down(at.lat) - p.y) * p.scale + p.h / 2 });

/** A point near the edge is not seen well enough. */
export const wellInside = (at: { x: number; y: number }, w: number, h: number) => at.x > w * 0.12 && at.x < w * 0.88 && at.y > h * 0.12 && at.y < h * 0.88;

/** Widths of the lines at zoom 8 and 12, px: one set for both maps. */
export const LINES = {
  river: [0.8, 2.4],
  mainEdge: [2.6, 6], edge: [1.8, 4],
  main: [1.3, 3.4], road: [0.8, 2],
  shore: [1.2, 1.2],
} as const;
export const CONTOURS_FROM = 9;
