import { describe, expect, it } from 'vitest';
import { EAST, inFrame, NORTH, SOUTH, WEST } from './frame';
import { across, centred, down, HOME, planOf, spot, wellInside, zoomOf, type Plan } from './plan';

const sees = (p: Plan) => ({
  left: p.x - p.w / 2 / p.scale, right: p.x + p.w / 2 / p.scale, top: p.y - p.h / 2 / p.scale, bottom: p.y + p.h / 2 / p.scale,
});
/** Nothing past the data is on the picture. */
const within = (p: Plan) => {
  const s = sees(p);
  expect(s.left).toBeGreaterThanOrEqual(across(WEST) - 1e-9);
  expect(s.right).toBeLessThanOrEqual(across(EAST) + 1e-9);
  expect(s.top).toBeGreaterThanOrEqual(down(NORTH) - 1e-9);
  expect(s.bottom).toBeLessThanOrEqual(down(SOUTH) + 1e-9);
};

describe('the picture of the map', () => {
  it('fits the lake into a wide box, with room around', () => {
    const p = planOf(1000, 660);
    const a = spot(p, { lon: HOME[0][0], lat: HOME[1][1] });
    const b = spot(p, { lon: HOME[1][0], lat: HOME[0][1] });
    expect(Math.min(a.x, a.y)).toBeCloseTo(12, 0);
    expect(Math.abs(b.x + a.x - 1000)).toBeLessThan(2); // in the middle, but for the edge of the data
    within(p);
  });

  it('never shows past the data on a phone, for a village at the edge too', () => {
    within(planOf(390, 429));
    const corner = { lat: NORTH - 0.01, lon: EAST - 0.01 };
    expect(inFrame(corner.lat, corner.lon)).toBe(true);
    within(planOf(390, 429, corner));
    within(centred(planOf(390, 429), corner));
  });

  it('puts a village in the middle, at the zoom of the live map', () => {
    const at = { lat: 40.2, lon: 45.6 };
    const p = planOf(390, 429, at);
    expect(zoomOf(p)).toBeCloseTo(11, 5);
    expect(spot(p, at)).toEqual({ x: 195, y: 214.5 });
    expect(wellInside(spot(p, at), 390, 429)).toBe(true);
    expect(wellInside({ x: 10, y: 200 }, 390, 429)).toBe(false);
  });
});
