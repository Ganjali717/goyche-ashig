import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';

// One standard for the portraits (Ganjali 27.12): every frame is 4:5, with a
// photo or without, and nothing moves when the photos come.
interface Card { displayName: string; image?: object }
const svg = (w: number, h: number) => `<svg xmlns="http://www.w3.org/2000/svg" width="${String(w)}" height="${String(h)}"><rect width="100%" height="100%" fill="#777"/></svg>`;

/** The first ashiq gets a portrait, the second a picture that is not cut yet.
 * The photos come when the returned function is called, not before. */
async function withPhotos(page: Page): Promise<() => void> {
  let release = () => {};
  const come = new Promise<void>((resolve) => { release = resolve; });
  await page.route('**/test-photo/**', async (r) => {
    await come;
    await r.fulfill({ contentType: 'image/svg+xml', body: r.request().url().includes('wide') ? svg(1600, 600) : svg(640, 800) });
  });
  const pic = (srcs: object[]) => ({ srcs, alt: 'Portret', caption: '', author: 'A. Müəllif', license: 'CC BY 4.0', licenseUrl: null, sourceUrl: null });
  await page.route(/\/api\/v1\/ashiqs(\?|$)/, async (r) => {
    const res = await r.fetch();
    const body = (await res.json()) as { items: Card[] };
    body.items.forEach((a, i) => {
      if (i === 0) a.image = pic([{ url: '/test-photo/a.svg', mime: 'image/webp', width: 640, height: 800 }]);
      if (i === 1) a.image = pic([{ url: '/test-photo/wide.svg', mime: 'image/webp', width: 1280 }]);
    });
    await r.fulfill({ response: res, json: body });
  });
  return release;
}

for (const width of [1440, 390]) {
  test(`the list of ashiqs: one ratio, no jump, initials ${String(width)}`, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    const photosCome = await withPhotos(page);
    await page.goto('/ashiqlar');
    const cards = page.locator('.people .medallion');
    await expect(cards.first()).toBeVisible();
    const ratios = () => cards.evaluateAll((all) => all.map((e) => { const r = e.getBoundingClientRect(); return { ratio: Math.round((r.height / r.width) * 100), top: Math.round(r.top + scrollY) }; }));
    // The letters are in their own face and the page has come to rest, so
    // only the photos can move anything.
    await page.evaluate(async () => {
      await document.fonts.ready;
      await Promise.all(document.getAnimations().map((a) => a.finished.catch(() => null)));
    });
    const early = await ratios();
    expect(await page.locator('.people .medallion img').first().evaluate((x) => (x as HTMLImageElement).naturalWidth)).toBe(0);
    photosCome();
    expect(early.length).toBeGreaterThan(2);
    expect(new Set(early.map((x) => x.ratio))).toEqual(new Set([125]));
    await expect.poll(() => page.locator('.people .medallion img').evaluateAll((all) => all.every((x) => (x as HTMLImageElement).naturalWidth > 0))).toBe(true);
    expect(await ratios()).toEqual(early);
    const img = page.locator('.people .medallion img').first();
    await expect(img).toHaveAttribute('width', '640');
    await expect(img).toHaveAttribute('height', '800');
    // «Nümunə aşıq 3» has no photo.
    const none = page.locator('.person').filter({ has: page.locator('.medallion.none') }).first();
    await expect(none.locator('.medallion b')).toHaveText(/^\p{Lu}{1,2}$/u);
    await expect(none.locator('.medallion')).toContainText('portret yoxdur');
  });
}

for (const [name, colour] of [['light', 'normal'], ['dark', 'dark']] as const) {
  test(`the placeholder in the ${name} theme`, async ({ page }) => {
    await page.addInitScript((c) => { localStorage.setItem('gorme', JSON.stringify({ colour: c })); }, colour);
    await page.goto('/ashiq/numune-asiq-1');
    const box = page.locator('.profile-top .medallion.none');
    await expect(box).toBeVisible();
    await expect(page.locator('html.v-dark')).toHaveCount(name === 'dark' ? 1 : 0);
    await expect(box.locator('b')).toHaveText('N');
    await page.evaluate(() => Promise.all(document.getAnimations().map((a) => a.finished.catch(() => null))));
    const res = await new AxeBuilder({ page }).include('.profile-top').analyze();
    expect(res.violations).toEqual([]);
  });
}

test('the picture for messengers is one of the ashiq, 1200×630', async ({ page, request }) => {
  const html = await (await request.get('/ashiq/numune-asiq-1')).text();
  const og = /property="og:image" content="([^"]+)"/.exec(html)?.[1] ?? '';
  expect(og).toContain('/og/ashiq/numune-asiq-1.jpg?v=');
  await page.goto('/ashiqlar');
  const u = new URL(og);
  const res = await request.get(u.pathname + u.search);
  expect(res.headers()['content-type']).toBe('image/jpeg');
  const size = await page.evaluate(async (src) => { const im = new Image(); im.src = src; await im.decode(); return [im.naturalWidth, im.naturalHeight]; }, u.pathname + u.search);
  expect(size).toEqual([1200, 630]);
  expect((await request.get('/og/ashiq/yoxdur.jpg')).status()).toBe(404);
});
