import { readFileSync } from 'node:fs';
import { expect, test } from '@playwright/test';

// research/goyce-seirler → api import → the site (EM 27.12): a poem has its
// text and the book with the page; one without a text is not on the site.
interface Poem { id: string; slug: string; title: string; text: { published: string }; book: { title: string; pages: string } | null; wikisource: { title: string; url: string } | null }
const read = (f: string) => JSON.parse(readFileSync(new URL(`../../research/goyce-seirler/data/${f}`, import.meta.url), 'utf8')) as { items: unknown[] };
const poems = read('poems.json').items as Poem[];
const held = read('held-back.json').items as { title: string; poemId?: string }[];
const line = (p: Poem) => p.text.published.split('\n')[0] ?? '';

test('a poem from the book: text, source, page', async ({ page }) => {
  const p = poems.find((x) => x.id === 'poem-elesger-a-yaga-meni');
  if (!p?.book) throw new Error('not in the package');
  await page.goto(`/seir/${p.slug}`);
  await expect(page.getByText(line(p))).toBeVisible();
  const sources = page.locator('#menbeler');
  await expect(sources).toContainText(p.book.title);
  await expect(sources).toContainText(`s. ${p.book.pages}`);
  await expect(page.getByText('Mənbə göstərilməyib')).toHaveCount(0);
});

test('a poem from Wikisource names the revision', async ({ page }) => {
  const p = poems.find((x) => !x.book);
  if (!p?.wikisource) throw new Error('not in the package');
  await page.goto(`/seir/${p.slug}`);
  await expect(page.getByText(line(p))).toBeVisible();
  await expect(page.locator('#menbeler')).toContainText(`Vikimənbə: ${p.wikisource.title}`);
  await expect(page.locator('#menbeler a').first()).toHaveAttribute('href', p.wikisource.url);
});

test('all the texts are on the site, and nothing that is held back', async ({ request }) => {
  const list = (await (await request.get('/api/v1/poems?limit=1')).json()) as { total: number };
  expect(list.total).toBe(poems.length);
  const ids = held.flatMap((x) => (x.poemId ? [x.poemId] : []));
  expect(ids).toHaveLength(14);
  for (const id of ids) expect((await request.get(`/api/v1/poems/${id.replace(/^poem-/, '')}`)).status(), id).toBe(404);
});
