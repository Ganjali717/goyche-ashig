// docs/OWNER-GUIDE.md as a PDF for the client. Needs pandoc and the Chromium
// of Playwright (PW_CHROMIUM may point at another one).
//   node scripts/guide-pdf.mjs
import { execFileSync } from 'node:child_process';
import { readFileSync, rmSync, writeFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { fileURLToPath, pathToFileURL } from 'node:url';

const at = (p) => fileURLToPath(new URL(p, import.meta.url));
const { chromium } = createRequire(at('../frontend/package.json'))('@playwright/test');
const mark = readFileSync(at('../frontend/src/assets/brand/logo-mark.svg'), 'utf8');
const body = execFileSync('pandoc', ['-f', 'gfm', '-t', 'html5', at('../docs/OWNER-GUIDE.md')], { encoding: 'utf8' })
  .replace(/<h1[^>]*>[\s\S]*?<\/h1>/, '');
const html = `<!DOCTYPE html><html lang="az"><head><meta charset="utf-8"><title>Göyçə Aşıq Məktəbi — sahibin bələdçisi</title><style>
@page{size:A4;margin:18mm 16mm 20mm}
body{font:11pt/1.5 Arial,'Liberation Sans',sans-serif;color:#1b1916}
.cover{height:250mm;display:flex;flex-direction:column;justify-content:center;align-items:center;text-align:center;background:#24403b;color:#fff;border-radius:6mm;break-after:page;-webkit-print-color-adjust:exact}
.cover svg{width:46mm;height:46mm}.cover h1{font:700 30pt Georgia,'Liberation Serif',serif;margin:10mm 0 2mm}.cover p{margin:0;font-size:13pt;color:#d9b36a}
h2{font:700 18pt Georgia,'Liberation Serif',serif;color:#24403b;border-bottom:.6mm solid #b88a3e;padding-bottom:1.5mm;margin:9mm 0 3mm;break-after:avoid}
h3{font-size:13pt;color:#8f2d2a;margin:6mm 0 2mm;break-after:avoid}
p{margin:0 0 3mm}li{margin-bottom:1mm}a{color:#8f2d2a}
img{display:block;max-width:100%;max-height:105mm;margin:2mm auto 4mm;border:.3mm solid #ddd8cd;border-radius:2mm;break-inside:avoid}
table{width:100%;border-collapse:collapse;margin:0 0 4mm;font-size:10pt}th,td{border:.2mm solid #ddd8cd;padding:1.8mm 2.2mm;text-align:left;vertical-align:top}th{background:#f1eee8;-webkit-print-color-adjust:exact}tr{break-inside:avoid}thead{display:table-header-group}
code{font:10pt 'Liberation Mono',monospace;background:#f1eee8;padding:0 1mm;border-radius:1mm;overflow-wrap:anywhere}
</style></head><body><section class="cover">${mark}<h1>Sahibin bələdçisi</h1><p>Göyçə Aşıq Məktəbi · goycheashig.az</p></section>${body}</body></html>`;

const tmp = at('../docs/.owner-guide.html'); // beside the pictures it names
writeFileSync(tmp, html);
const browser = await chromium.launch(process.env.PW_CHROMIUM ? { executablePath: process.env.PW_CHROMIUM } : {});
try {
  const page = await browser.newPage();
  await page.goto(pathToFileURL(tmp).href, { waitUntil: 'networkidle' });
  const broken = await page.evaluate(() => [...document.images].filter((i) => !i.naturalWidth).map((i) => i.src));
  if (broken.length) throw new Error(`no picture: ${broken.join(', ')}`);
  await page.pdf({
    path: at('../docs/OWNER-GUIDE.pdf'), preferCSSPageSize: true, printBackground: true, displayHeaderFooter: true, outline: true, tagged: true,
    headerTemplate: '<span></span>', footerTemplate: '<div style="width:100%;font:8pt Arial;color:#5a544b;text-align:center"><span class="pageNumber"></span> / <span class="totalPages"></span></div>',
  });
} finally {
  await browser.close();
  rmSync(tmp, { force: true });
}
