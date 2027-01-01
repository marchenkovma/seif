// Страницы на других языках: всё ли переведено и помещается ли в окно.
import { createRequire } from 'module'; import fs from 'fs';
const { chromium } = createRequire(process.env.PLAYWRIGHT_FROM + '/')('playwright-core');
const S = import.meta.dirname; let fails = 0; const ok = (n, c, x = '') => { if (!c) fails++; console.log(`l ${c ? 'ok  ' : 'FAIL'} ${n} ${x}`); };
const russian = (p) => p.evaluate(() => { const s = [document.title]; const w = document.createTreeWalker(document.documentElement, NodeFilter.SHOW_TEXT); while (w.nextNode()) if (!/SCRIPT|STYLE|OPTION/.test(w.currentNode.parentNode.nodeName)) s.push(w.currentNode.data); for (const e of document.querySelectorAll('[placeholder],[aria-label]')) s.push(e.getAttribute('placeholder') ?? '', e.getAttribute('aria-label') ?? ''); return s.filter((x) => /[а-яё]/i.test(x) || /^[a-z]+(\.[a-z0-9_]+)+$/.test(x.trim())).join('|'); });
const wide = (p) => p.evaluate(() => document.documentElement.scrollWidth > innerWidth);
try {
  const b = await chromium.launch({ headless: true, executablePath: process.env.CHROMIUM, args: ['--no-sandbox'] });
  for (const l of ['en', 'de', 'pt-BR', 'ja']) {
    const p = await b.newPage({ viewport: { width: 720, height: 520 } });
    let open = false; await p.exposeFunction('seifCall', (k, r) => { open ||= r.op === 'unlock'; const a = { status: { path: '/x/notes.dat', unlocked: open }, unlock: { unlocked: true }, list: { unlocked: true, total: 1, items: [{ id: '1', title: 'Mail', username: 'dev', folder: 'Work' }], folders: [{ name: 'Work', count: 1 }] }, get: { unlocked: true, data: { id: '1', title: 'Mail', username: 'dev', password: 'x', url: '', folder: 'Work', notes: '' } } }[r.op] ?? { unlocked: true }; p.evaluate(([i, x]) => window.seifAnswer(i, x), [r.id, a]); });
    await p.setContent(fs.readFileSync(`${S}/page-${l}.html`, 'utf8')); await p.waitForSelector('#lock:visible'); ok(`${l} lock`, !await russian(p), await russian(p)); ok(`${l} lang`, await p.evaluate(() => document.documentElement.lang) === l); await p.screenshot({ path: `${S}/lock-${l}.png` });
    await p.fill('#pw1', 'x'); await p.press('#pw1', 'Enter'); await p.click('#list button'); await p.waitForSelector('#view:visible'); ok(`${l} vault`, !await russian(p), await russian(p)); ok(`${l} fits`, !await wide(p)); await p.screenshot({ path: `${S}/lang-${l}.png` }); await p.click('#edit'); await p.waitForSelector('#form:visible'); ok(`${l} form`, !await russian(p) && !await wide(p), await russian(p)); await p.click('#open-settings'); await p.screenshot({ path: `${S}/lang-settings-${l}.png` }); await p.close();
  }
  await b.close();
  for (const [v, id] of [['chrome', 'baogiofdhfdpegpjfaoehlgcpcijlnbj']]) for (const l of ['en', 'ja']) {
    const ext = `${process.env.SEIF}/dist/${v}/extension`;
    const c = await chromium.launchPersistentContext(`${S}/prof-l-${v}-${l}`, { headless: false, executablePath: process.env.CHROMIUM, env: { ...process.env, LANGUAGE: l }, args: [`--lang=${l}`, `--disable-extensions-except=${ext}`, `--load-extension=${ext}`, '--no-sandbox', '--ozone-platform=x11'] });
    for (const page of ['setup.html', 'edit.html', 'about.html']) { const p = await c.newPage(); await p.goto(`chrome-extension://${id}/${page}`); await p.waitForTimeout(500); ok(`${v} ${l} ${page}`, !await russian(p) && await p.evaluate(() => document.documentElement.lang) === l, await russian(p)); await p.screenshot({ path: `${S}/lang-${v}-${l}-${page}.png`, fullPage: true }); }
    const p = await c.newPage(); await p.goto(`chrome-extension://${id}/edit.html`); const m = await p.evaluate(() => chrome.runtime.getManifest()); ok(`${v} ${l} manifest`, m.name.startsWith('Seif') && !/[а-яё]|__MSG/i.test(m.name + m.description) && m.description.length <= 132, m.name); await c.close();
  }
} catch (e) { ok('no exception', false, e.message); }
process.exit(fails ? 1 : 0);
