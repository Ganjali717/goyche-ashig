// The ground of the link pictures of ashiqs (1200×630), drawn from the same
// placeholder the site shows; the server adds the initials or the photo, the
// name and the brand (backend/internal/sharecard). Run after a change of
// frontend/src/assets/brand/portrait.svg or of the colours:
//   node scripts/share-card.mjs
import { readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
const { chromium } = createRequire(new URL('../frontend/package.json', import.meta.url))('@playwright/test');
const at = (p) => new URL(`../${p}`, import.meta.url);
const css = readFileSync(at('frontend/src/styles/tokens.css'), 'utf8');
const svg = Buffer.from(readFileSync(at('frontend/src/assets/brand/portrait.svg'))).toString('base64');
const b = await chromium.launch(process.env.PW_CHROMIUM ? { executablePath: process.env.PW_CHROMIUM } : {});
const p = await b.newPage({ viewport: { width: 1200, height: 630 } });
await p.setContent(`<style>${css}
body{margin:0;width:1200px;height:630px;position:relative;overflow:hidden;background:var(--night)}
.who{position:absolute;inset:0 auto 0 0;width:504px;background:var(--parch2)}
.who i{position:absolute;inset:0;background:color-mix(in srgb,var(--gold) 80%,var(--parch2));mask:url(data:image/svg+xml;base64,${svg}) center/cover}
svg{position:absolute;left:504px;top:0}</style>
<div class="who"><i></i></div>
<svg width="696" height="630" fill="none" stroke="#d9b36a">
<g opacity=".28"><path d="M0 560C180 440 360 560 696 400"/><path d="M0 580C190 470 370 580 696 424"/><path d="M0 600C200 500 380 600 696 448"/></g>
<path stroke-width="3" d="M72 398h96"/></svg>`);
await p.screenshot({ path: at('backend/internal/sharecard/assets/ground.png').pathname });
await b.close();
