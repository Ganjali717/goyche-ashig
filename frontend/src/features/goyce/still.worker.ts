/// <reference lib="webworker" />
import type { Colours } from './view';
import { EAST, NORTH, SOUTH, WEST } from './frame';
import { across, CONTOURS_FROM, down, LINES, zoomOf, type Plan } from './plan';
import { shade } from './relief';

// Draws the map as a still picture away from the page: reading the data and
// colouring the hills would hold a phone for seconds (#236). The same data,
// colours, widths and order as in view.ts.
export interface Order { canvas?: OffscreenCanvas; plan: Plan; colours: Colours; ratio: number; base: string; relief: string; contours: string }

type Line = [number, number][];
interface Feature { properties: { k?: string; c?: number; h?: number }; geometry: { type: string; coordinates: Line | Line[] | Line[][] } }

let canvas: OffscreenCanvas | undefined;
const files = new Map<string, Promise<unknown>>();
const once = <T>(url: string, read: (r: Response) => Promise<T>): Promise<T> => {
  let f = files.get(url) as Promise<T> | undefined;
  if (!f) {
    f = fetch(url).then((r) => {
      if (!r.ok) throw new Error(`map: ${String(r.status)}`);
      return read(r);
    });
    files.set(url, f);
  }
  return f;
};
const features = (url: string) => once(url, async (r) => ((await r.json()) as { features: Feature[] }).features);

const rgb = (c: readonly number[]) => `rgb(${c.join(',')})`;
const linesOf = (f: Feature): Line[] => (f.geometry.type === 'LineString' ? [f.geometry.coordinates as Line] : (f.geometry.coordinates as Line[]));

let last = 0;
async function draw(o: Order): Promise<void> {
  const me = ++last;
  canvas = o.canvas ?? canvas;
  const [base, hills] = await Promise.all([features(o.base), once(o.relief, async (r) => createImageBitmap(await r.blob()))]);
  const zoom = zoomOf(o.plan);
  const contours = !o.colours.plain && zoom >= CONTOURS_FROM ? await features(o.contours) : [];
  const g = canvas?.getContext('2d');
  if (!canvas || !g) throw new Error('no 2d canvas');
  if (me !== last) return; // a newer picture was asked for
  const { plan: p, colours: c } = o;
  canvas.width = Math.round(p.w * o.ratio);
  canvas.height = Math.round(p.h * o.ratio);
  g.setTransform(o.ratio, 0, 0, o.ratio, 0, 0);
  const x = (lon: number) => (across(lon) - p.x) * p.scale + p.w / 2;
  const y = (lat: number) => (down(lat) - p.y) * p.scale + p.h / 2;
  g.fillStyle = rgb(c.land);
  g.fillRect(0, 0, p.w, p.h);
  if (!c.plain) {
    const s = new OffscreenCanvas(hills.width, hills.height);
    const sg = s.getContext('2d', { willReadFrequently: true });
    if (!sg) throw new Error('no 2d canvas');
    sg.drawImage(hills, 0, 0);
    const px = sg.getImageData(0, 0, s.width, s.height);
    shade(px.data, c.dark, c.light);
    sg.putImageData(px, 0, 0);
    g.drawImage(s, x(WEST), y(NORTH), x(EAST) - x(WEST), y(SOUTH) - y(NORTH));
  }
  const k = Math.min(Math.max((zoom - 8) / 4, 0), 1);
  g.lineJoin = 'round';
  g.lineCap = 'round';
  const trace = (lines: Line[]) => {
    g.beginPath();
    for (const l of lines) l.forEach(([lon, lat], i) => { if (i) g.lineTo(x(lon), y(lat)); else g.moveTo(x(lon), y(lat)); });
  };
  const stroke = (what: Feature[], colour: readonly number[], [from, to]: readonly [number, number]) => {
    g.strokeStyle = rgb(colour);
    g.lineWidth = from + (to - from) * k;
    for (const f of what) { trace(linesOf(f)); g.stroke(); }
  };
  const of = (...kinds: string[]) => base.filter((f) => kinds.includes(f.properties.k ?? ''));
  g.globalAlpha = 0.35 * Math.min(Math.max(zoom - 9, 0), 1);
  for (const f of contours) stroke([f], c.contour, (f.properties.h ?? 1) % 500 === 0 ? [1, 1] : [0.5, 0.5]);
  g.globalAlpha = 1;
  stroke(of('river'), c.water, LINES.river);
  g.fillStyle = rgb(c.water);
  for (const f of of('lake', 'water')) { trace(linesOf(f)); g.fill('evenodd'); }
  stroke(of('lake'), c.shore, LINES.shore);
  const main = of('road').filter((f) => f.properties.c === 1);
  const other = of('road').filter((f) => f.properties.c !== 1);
  stroke(main, c.land, LINES.mainEdge);
  stroke(other, c.land, LINES.edge);
  stroke(main, c.road, LINES.main);
  stroke(other, c.road, LINES.road);
}

self.onmessage = (e: MessageEvent<Order>) => {
  draw(e.data).then(
    () => { self.postMessage('drawn'); },
    () => { self.postMessage('failed'); },
  );
};
