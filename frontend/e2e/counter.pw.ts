import { expect, test } from '@playwright/test';
import { stub } from './cmsStub';
import { routes } from './routes';

// #237: Cloudflare puts its visit counter into every page that allows it. The
// policy of the site lets that one script run, and the console stays clean.
const SRC = 'https://static.cloudflareinsights.com/beacon.min.js/vce701823e78c4301a35b7e07294d87301792088814092';

test('the visit counter runs on the site and never in the office', async ({ page }) => {
  test.setTimeout(180_000);
  const bad: string[] = [];
  page.on('console', (m) => { if (m.type() === 'error' || /Content Security Policy|Permissions-Policy/i.test(m.text())) bad.push(`${page.url()}: ${m.text()}`); });
  page.on('pageerror', (e) => bad.push(`${page.url()}: ${e.message}`));
  await stub(page);
  let ran = 0;
  await page.route(`${SRC}`, (r) => {
    ran++;
    return r.fulfill({ contentType: 'text/javascript', headers: { 'access-control-allow-origin': '*' }, body: "navigator.sendBeacon('/cdn-cgi/rum', '{}');" });
  });
  await page.route('**/cdn-cgi/rum', (r) => r.fulfill({ status: 204 }));
  // What Cloudflare does on the way: adds the script unless told «no-transform».
  await page.route((u) => u.host === 'localhost:4173' && !/^\/(api|assets|cdn-cgi)\//.test(u.pathname), async (route) => {
    if (route.request().resourceType() !== 'document') return route.fallback();
    const res = await route.fetch();
    if (res.headers()['cache-control']?.includes('no-transform')) return route.fulfill({ response: res });
    const body = (await res.text()).replace('</body>', `<script type="module" src="${SRC}" crossorigin="anonymous"></script></body>`);
    return route.fulfill({ response: res, body });
  });
  const site = routes.filter((x) => !x.path.startsWith('/cms'));
  for (const r of site) {
    const before = ran;
    await page.goto(r.path);
    await page.waitForLoadState('networkidle');
    expect(ran, r.path).toBe(before + 1);
  }
  const all = ran;
  for (const p of ['/cms/login', '/cms/reset', '/cms']) {
    const res = await page.goto(p);
    await page.waitForLoadState('networkidle');
    expect(res?.headers()['content-security-policy'], p).not.toContain('cloudflareinsights');
  }
  expect(ran, 'in the office').toBe(all);
  // The browser itself notes that the page of 404 answered 404.
  expect(bad.filter((x) => !(x.includes('/yoxdur-bele-sehife') && x.includes('404')))).toEqual([]);
});
