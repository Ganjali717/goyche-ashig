import { execFileSync } from 'node:child_process';
import { mkdtempSync, readFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { expect, test, type Page } from '@playwright/test';
import { NEW_FIELDS } from '../src/features/cms/model';
import { signIn } from './signIn';

// A portrait from the upload to the site (Ganjali 27.12): cut to 4:5 by the
// media worker, cut anew when the editor drags the point, and gone with the
// rights. The picture is drawn by ffmpeg: red on the left, blue on the right.
test.skip(!process.env.E2E_S3 || process.env.E2E_RUN !== 'bos', 'needs an object store (S3_ENDPOINT)');
test.describe.configure({ mode: 'serial', timeout: 150_000 });

let page: Page;
let csrf = '';
const slug = 'portret-sinagi';
interface Doc { id: string; rev: number; fields: Record<string, unknown>; editorial: Record<string, unknown>; kind: string }

async function call(method: string, path: string, data?: unknown): Promise<Doc> {
  const res = await page.request.fetch(`/api/v1/cms${path}`, { method, data, headers: { 'X-CSRF-Token': csrf, Origin: new URL(page.url()).origin } });
  expect(res.ok(), `${method} ${path}: ${await res.text()}`).toBe(true);
  return (await res.json()) as Doc;
}
interface Src { url: string; width: number; height?: number; mime: string }
const portrait = async () => ((await (await page.request.get(`/api/v1/ashiqs/${slug}`)).json()) as { image?: { srcs: Src[] } }).image?.srcs.filter((x) => x.height && x.mime === 'image/webp') ?? [];
/** The colour in the middle of a file. */
const colour = async (url: string) => {
  const b64 = (await (await page.request.get(url)).body()).toString('base64');
  return page.evaluate(async (b64) => {
    const im = new Image();
    im.src = `data:image/webp;base64,${b64}`;
    await im.decode();
    const c = document.createElement('canvas');
    c.width = im.naturalWidth;
    c.height = im.naturalHeight;
    const x = c.getContext('2d');
    x?.drawImage(im, 0, 0);
    const [r = 0, , b = 0] = x?.getImageData(c.width / 2, c.height / 2, 1, 1).data ?? [];
    return `${String(im.naturalWidth)}x${String(im.naturalHeight)} ${r > b ? 'red' : 'blue'}`;
  }, b64);
};

test.beforeAll(async ({ browser }) => {
  page = await (await browser.newContext({ viewport: { width: 1440, height: 1000 } })).newPage();
  await signIn(page, 'demo-admin@goyce.local');
  csrf = ((await (await page.request.get('/api/v1/cms/session')).json()) as { user: { csrfToken: string } }).user.csrfToken;
});
test.afterAll(() => page.context().close());

let media = '';
async function rights(to: string) {
  const { rev, fields, editorial } = await call('GET', `/items/media/${media}`);
  await call('PUT', `/items/media/${media}`, { rev, fields, editorial: { ...editorial, rights: to } });
}

test('an ashiq without a picture has the placeholder with initials', async () => {
  const doc = await call('POST', '/items/ashiq', {
    relations: [], fields: { ...NEW_FIELDS.ashiq, slug, displayName: 'Aşıq Portret Sınağı', role: 'ifaci' },
    editorial: { sourceStatus: 'checking', rights: 'open', editorNote: null, sourceIds: [], isSample: false },
  });
  await page.goto(`/ashiq/${slug}`);
  await expect(page.locator('.medallion.none b')).toHaveText('PS');
  expect(await portrait()).toEqual([]);
  await page.goto(`/cms/material/ashiq/${doc.id}`);
});

test('a chosen picture is cut to 4:5, a dragged point cuts it anew', async () => {
  const file = join(mkdtempSync(join(tmpdir(), 'goyce-portrait-')), 'p.png');
  execFileSync('ffmpeg', ['-loglevel', 'error', '-f', 'lavfi', '-i', 'color=red:s=800x800', '-f', 'lavfi', '-i', 'color=blue:s=800x800', '-filter_complex', 'hstack', '-frames:v', '1', file]);
  const field = page.getByRole('group', { name: 'Portret' });
  await field.locator('input[type=file]').setInputFiles({ name: 'p.png', mimeType: 'image/png', buffer: readFileSync(file) });
  const link = field.getByRole('link');
  await expect(link).toBeVisible({ timeout: 30_000 });
  media = decodeURIComponent((await link.getAttribute('href'))?.split('/').pop() ?? '');
  await rights('open');
  await page.getByRole('button', { name: 'Yadda saxla', exact: true }).click();
  await expect.poll(async () => (await portrait()).length, { timeout: 100_000, intervals: [2000] }).toBeGreaterThan(0);
  const before = await portrait();
  for (const x of before) expect((x.height ?? 0) / x.width).toBe(1.25);
  expect(before.map((x) => x.width)).toEqual([320, 640]);

  await page.reload();
  const box = await field.locator('.cms-frame-box').boundingBox();
  if (!box) throw new Error('no frame');
  await expect(field.getByRole('status')).toContainText('Şəkildə üz tapılmadı');
  const put = async (x: number) => {
    await page.mouse.click(box.x + box.width * x, box.y + box.height * 0.4);
    await page.getByRole('button', { name: 'Yadda saxla', exact: true }).click();
  };
  await put(0.1);
  await expect.poll(async () => { const u = (await portrait())[0]?.url ?? ''; return u !== before[0]?.url && (await colour(u)); }, { timeout: 100_000, intervals: [2000] }).toBe('320x400 red');
  // Now the point is dragged to the other side.
  await page.mouse.move(box.x + box.width * 0.1, box.y + box.height * 0.4);
  await page.mouse.down();
  await page.mouse.move(box.x + box.width * 0.9, box.y + box.height * 0.4, { steps: 8 });
  await page.mouse.up();
  await expect(field.locator('.crop')).toHaveCount(0);
  await page.getByRole('button', { name: 'Yadda saxla', exact: true }).click();
  await expect.poll(async () => colour((await portrait())[0]?.url ?? ''), { timeout: 100_000, intervals: [2000] }).toBe('320x400 blue');
});

test('restricted: the site goes back to the placeholder', async () => {
  await rights('restricted');
  await expect.poll(async () => (await portrait()).length, { timeout: 60_000, intervals: [2000] }).toBe(0);
  await page.goto(`/ashiq/${slug}`);
  await expect(page.locator('.medallion.none b')).toHaveText('PS');
});
