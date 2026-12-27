import baseUrl from '@assets/map/base.json?url';
import contoursUrl from '@assets/map/contours.json?url';
import reliefUrl from '@assets/map/relief-small.webp';
import { centred, planOf, spot, wellInside, type Point } from './plan';
import type { Order } from './still.worker';
import type { Colours, View } from './view';

/** Phones get a picture of the map first: the live one (WebGL and its
 * library) holds their processor for seconds, and most visitors only scroll
 * past or touch a village, which works on the picture (#236). */
export const stillFirst = (box: HTMLElement) =>
  (box.clientWidth < 600 || window.matchMedia('(pointer: coarse)').matches) && 'OffscreenCanvas' in window && 'transferControlToOffscreen' in HTMLCanvasElement.prototype;

/** The map as a picture, drawn by a worker. `zoom` belongs to the live map. */
export async function openStill(box: HTMLElement, o: { colours: Colours; focus?: Point; onMove: () => void }): Promise<View> {
  const worker = new Worker(new URL('./still.worker.ts', import.meta.url), { type: 'module' });
  const el = document.createElement('canvas');
  const canvas = el.transferControlToOffscreen();
  let colours = o.colours;
  let plan = planOf(box.clientWidth, box.clientHeight, o.focus);
  const send = (first?: OffscreenCanvas) => {
    const order: Order = { canvas: first, plan, colours, ratio: Math.min(window.devicePixelRatio, 2), base: baseUrl, relief: reliefUrl, contours: contoursUrl };
    worker.postMessage(order, first ? [first] : []);
  };
  const done = new Promise<void>((yes, no) => {
    worker.onmessage = (e: MessageEvent<string>) => { if (e.data === 'drawn') yes(); else no(new Error('map')); };
    worker.onerror = () => { no(new Error('map')); };
  });
  send(canvas);
  await done.catch((e: unknown) => {
    worker.terminate();
    throw e;
  });
  box.append(el);
  const sized = new ResizeObserver(() => {
    if (box.clientWidth === plan.w && box.clientHeight === plan.h) return;
    plan = planOf(box.clientWidth, box.clientHeight, o.focus);
    send();
    o.onMove();
  });
  sized.observe(box);
  return {
    project: (lat, lon) => spot(plan, { lat, lon }),
    zoom: () => undefined,
    show: (at) => {
      if (at && wellInside(spot(plan, at), plan.w, plan.h)) return;
      plan = at ? centred(plan, at) : planOf(plan.w, plan.h);
      send();
      o.onMove();
    },
    recolour: (c) => {
      colours = c;
      send();
    },
    close: () => {
      sized.disconnect();
      worker.terminate();
      el.remove();
    },
  };
}
