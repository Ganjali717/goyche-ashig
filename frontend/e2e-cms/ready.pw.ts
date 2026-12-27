import { execFileSync } from 'node:child_process';
import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';
import { signIn } from './signIn';

// The owner's decision of 27.12, end to end: a small package is imported,
// everything ready is published at once from the office, and the site shows
// the source of one record and says that the other has none.
test.skip(process.env.E2E_RUN !== 'bos', 'once is enough: the second run finds the records published');
test.describe.configure({ mode: 'serial', timeout: 90_000 });

const api = (...args: string[]) => execFileSync(process.env.E2E_API_BIN ?? 'api', args, { encoding: 'utf8' });
const PACKAGE = new URL('./packages/kicik/data', import.meta.url).pathname;
let page: Page;

test.beforeAll(async ({ browser }) => {
  api('import', PACKAGE);
  api('import', PACKAGE); // the second import changes nothing
  page = await (await browser.newContext({ viewport: { width: 1440, height: 1000 } })).newPage();
  await signIn(page, 'demo-science@goyce.local');
});
test.afterAll(async () => { await page.context().close(); });

const shot = async (p: Page, name: string) => {
  if (process.env.SHOTS_DIR) await p.screenshot({ path: `${process.env.SHOTS_DIR}/${name}.png` });
};
const draft = async (slug: string) => ((await (await page.request.get(`/api/v1/places/${slug}`)).json()) as { isDraft?: boolean }).isDraft === true;

test('the report of the command counts them and publishes nothing', async () => {
  const row = api('content', 'ready', '--dry-run').split('\n').find((l) => l.startsWith('place ')) ?? '';
  expect(row).toMatch(/lat: \d+, lon: \d+/);
  expect(await draft('e2e-menbeli')).toBe(true);
});

test('the office marks what has no source and lets it through', async () => {
  await page.goto('/cms/material?kind=place');
  await page.getByRole('button', { name: 'Mənbəsiz', exact: true }).click();
  await expect(page).toHaveURL(/source=none/);
  await expect(page.getByRole('link', { name: 'Mənbəsiz sınaq kəndi' })).toBeVisible();
  await expect(page.getByRole('link', { name: 'Mənbəli sınaq kəndi' })).toHaveCount(0);
  await page.getByRole('link', { name: 'Mənbəsiz sınaq kəndi' }).click();
  const note = page.getByRole('note').filter({ hasText: 'Mənbə göstərilməyib' });
  await expect(note).toContainText('Material dərc oluna bilər');
  await shot(page, 's37-redaktor');
  await note.getByRole('button', { name: 'Mənbə əlavə et' }).click();
  await expect(page.locator('[data-field=sources] :focus')).toHaveCount(1);
});

test('all that is ready goes out at once, after the list is confirmed', async () => {
  await page.goto('/cms/material');
  await page.getByRole('button', { name: 'Dərcə hazır olanlar' }).click();
  const box = page.getByRole('dialog');
  const row = box.getByRole('row').filter({ hasText: 'Məkan' });
  await expect(row).toContainText('En dairəsi');
  await shot(page, 's37-hazir-novler');
  await row.getByRole('button', { name: /Siyahı/ }).click();
  await expect(box.getByRole('checkbox', { name: 'Mənbəli sınaq kəndi' })).toBeChecked();
  await expect(box.getByRole('checkbox', { name: 'Mənbəsiz sınaq kəndi' })).toBeChecked();
  await expect(box.getByRole('checkbox', { name: 'Koordinatsız sınaq kəndi' })).toHaveCount(0);
  await expect(box.getByText(/Onların \d+ mənbəsi də dərc olunacaq/)).toBeVisible();
  await page.evaluate(() => Promise.all(document.getAnimations().map((a) => a.finished)));
  expect((await new AxeBuilder({ page }).include('dialog').analyze()).violations).toEqual([]);
  await shot(page, 's37-hazir-siyahi');
  expect(await draft('e2e-menbeli')).toBe(true); // nothing before the button
  await box.getByRole('button', { name: /^Hamısını dərc et/ }).click();
  await expect(box.getByText(/^\d+ material dərc olundu\.$/)).toBeVisible();
  await expect(box.getByRole('alert')).toHaveCount(0);
  expect(await draft('e2e-menbeli')).toBe(false);
  expect(await draft('e2e-menbesiz')).toBe(false);
  expect(await draft('e2e-yarimciq')).toBe(true);
  await box.getByRole('button', { name: 'Bağla' }).click();
  await page.goto('/cms/audit');
  await expect(page.getByText('Hazır materiallar birlikdə dərc olundu').first()).toBeVisible();
});

test('a publication without an author is marked, found by its filter and published with the rest', async () => {
  await page.goto('/cms/material?kind=publication');
  await page.getByRole('button', { name: 'Müəllifsiz', exact: true }).click();
  await expect(page).toHaveURL(/author=none/);
  await expect(page.getByRole('link', { name: 'Müəllifsiz sınaq kitabı' })).toBeVisible();
  await expect(page.getByRole('link', { name: 'Müəllifli sınaq kitabı' })).toHaveCount(0);
  await page.evaluate(() => Promise.all(document.getAnimations().map((a) => a.finished.catch(() => null))));
  await shot(page, 's38-muellifsiz-siyahi');
  await page.getByRole('link', { name: 'Müəllifsiz sınaq kitabı' }).click();
  const note = page.getByRole('note').filter({ hasText: 'Müəllif göstərilməyib' });
  await expect(note).toContainText('Nəşr dərc oluna bilər');
  await shot(page, 's38-muellifsiz-redaktor');
  await note.getByRole('button', { name: 'Müəllif əlavə et' }).click();
  await expect(page.locator('[data-field=authors] :focus')).toHaveCount(1);
  await page.goto('/cms/material?kind=publication');
  await page.getByRole('button', { name: 'Dərcə hazır olanlar' }).click();
  const box = page.getByRole('dialog');
  await expect(box.getByRole('listitem').filter({ hasText: 'Müəllifsiz sınaq kitabı' })).toContainText('müəllifsiz');
  await box.getByRole('button', { name: /^Hamısını dərc et/ }).click();
  await expect(box.getByText(/^\d+ material dərc olundu\.$/)).toBeVisible();
  const book = (await (await page.request.get('/api/v1/publications/e2e-muellifsiz')).json()) as { isDraft?: boolean };
  expect(book.isDraft ?? false).toBe(false);
});

for (const width of [1440, 390]) {
  test(`the pages say where the record is from, or that it is not said (${width} px)`, async ({ browser }) => {
    const visitor = await (await browser.newContext({ viewport: { width, height: 1000 } })).newPage();
    await visitor.goto('/yer/e2e-menbeli');
    const sources = visitor.locator('#menbeler');
    await expect(sources.getByText('Vikipediya: Sınaq kəndi')).toBeVisible();
    await expect(sources.getByRole('link')).toHaveAttribute('href', /title=Sınaq_kəndi&oldid=12345$/);
    await expect(visitor.getByText('Mənbə göstərilməyib')).toHaveCount(0);
    await sources.scrollIntoViewIfNeeded();
    await shot(visitor, `s37-menbeli-${String(width)}`);
    await visitor.goto('/yer/e2e-menbesiz');
    await expect(sources.getByRole('note')).toHaveText('Mənbə göstərilməyib');
    await visitor.evaluate(() => Promise.all(document.getAnimations().map((a) => a.finished.catch(() => null))));
    expect((await new AxeBuilder({ page: visitor }).include('#menbeler').analyze()).violations).toEqual([]);
    await sources.scrollIntoViewIfNeeded();
    await shot(visitor, `s37-menbesiz-${String(width)}`);
    await visitor.goto('/en/yer/e2e-menbesiz');
    await expect(sources.getByRole('note')).toHaveText('No source is given');
    await visitor.context().close();
  });
}

for (const width of [1440, 390]) {
  test(`the page of a publication says that no author is given (${String(width)} px)`, async ({ browser }) => {
    const visitor = await (await browser.newContext({ viewport: { width, height: 1000 } })).newPage();
    await visitor.goto('/kitabxana/e2e-muellifsiz');
    await expect(visitor.locator('.phead-lead')).toContainText('Müəllif göstərilməyib');
    await visitor.evaluate(() => Promise.all(document.getAnimations().map((a) => a.finished.catch(() => null))));
    expect((await new AxeBuilder({ page: visitor }).include('article').analyze()).violations).toEqual([]);
    await shot(visitor, `s38-muellifsiz-${String(width)}`);
    await visitor.goto('/en/kitabxana/e2e-muellifsiz');
    await expect(visitor.locator('.phead-lead')).toContainText('No author is given');
    await visitor.goto('/ru/kitabxana/e2e-muellifsiz');
    await expect(visitor.locator('.phead-lead')).toContainText('Автор не указан');
    await visitor.goto('/kitabxana/e2e-muellifli');
    await expect(visitor.locator('.phead-lead')).toContainText('Sınaq M.');
    await expect(visitor.getByText('Müəllif göstərilməyib')).toHaveCount(0);
    await visitor.context().close();
  });
}
