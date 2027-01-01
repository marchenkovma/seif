import { createRequire } from 'module'; import fs from 'fs'; import { spawn } from 'child_process';
const { chromium } = createRequire(process.env.PLAYWRIGHT_FROM + '/')('playwright-core');
const lang = process.argv[2], W = `${process.env.WORK}/${lang}`, OUT = `${process.env.SEIF}/docs/images`;
const ID = 'baogiofdhfdpegpjfaoehlgcpcijlnbj', MASTER = 'picture demo pass';
const env = { ...process.env, SEIF_LANG: lang, LANGUAGE: lang, WAYLAND_DISPLAY: '', PATH: `${W}/bin:${process.env.PATH}` };

// Программа seif в роли ядра: тот же протокол, что и с Chrome.
const host = spawn(`${W}/seif`, [`chrome-extension://${ID}/`], { env }); const wait = new Map(); let buf = Buffer.alloc(0), last = 1e6;
host.stdout.on('data', (d) => { buf = Buffer.concat([buf, d]); while (buf.length >= 4) { const n = buf.readUInt32LE(0); if (buf.length < 4 + n) break; const r = JSON.parse(buf.subarray(4, 4 + n)); buf = buf.subarray(4 + n); wait.get(r.id)?.(r); wait.delete(r.id); } });
const call = (r) => new Promise((done) => { r = { id: ++last, ...r }; wait.set(r.id, done); const b = Buffer.from(JSON.stringify(r)), l = Buffer.alloc(4); l.writeUInt32LE(b.length); host.stdin.write(Buffer.concat([l, b])); });
const must = async (r) => { const a = await call(r); if (a.error) throw new Error(a.error); return a; };
await must({ op: 'create', password: MASTER });
await must({ op: 'import', csv: fs.readFileSync(`${W}/demo.csv`).toString('base64') });

const prof = `${W}/prof`; fs.mkdirSync(`${prof}/NativeMessagingHosts`, { recursive: true });
fs.writeFileSync(`${prof}/NativeMessagingHosts/by.seif.host.json`, JSON.stringify({ ...JSON.parse(fs.readFileSync(`${process.env.SEIF}/packaging/windows/by.seif.host.json`)), path: `${W}/seif` }));
const ext = `${process.env.SEIF}/dist/chrome/extension`;
const ctx = await chromium.launchPersistentContext(prof, { headless: false, executablePath: process.env.CHROMIUM, env, deviceScaleFactor: 2, colorScheme: 'light', viewport: { width: 980, height: 640 }, args: [`--lang=${lang}`, `--disable-extensions-except=${ext}`, `--load-extension=${ext}`, '--no-sandbox', '--ozone-platform=x11'] });
ctx.setDefaultTimeout(15000);
const data = (b) => `data:image/png;base64,${b.toString('base64')}`;

// Окно
const w = await ctx.newPage(); await w.exposeFunction('seifSite', () => {});
await w.exposeFunction('seifCall', (k, r) => { call(r).then((a) => w.evaluate(([i, x]) => window.seifAnswer(i, x), [r.id, a])); });
await w.setContent(fs.readFileSync(`${W}/page.html`, 'utf8')); await w.waitForSelector('#vault:visible');
await w.click('#list button:has-text("GitHub")'); await w.waitForSelector('#view:visible'); await w.click('#copy-password'); await w.waitForFunction(() => document.getElementById('status').textContent);
await w.mouse.move(600, 560); const win = await w.screenshot();

// Расширение на странице входа GitHub: сам сайт не открывается, подставлен только его адрес.
const p = await ctx.newPage(); await p.setViewportSize({ width: 380, height: 600 });
await p.addInitScript(() => { if (globalThis.chrome?.tabs) chrome.tabs.query = async () => [{ id: 1, url: 'https://github.com/login' }]; if (globalThis.chrome?.scripting) chrome.scripting.executeScript = async () => [{ result: 200 }]; });
await p.goto(`chrome-extension://${ID}/popup.html`); await p.fill('#master', MASTER); await p.press('#master', 'Enter'); await p.waitForSelector('#here:visible');
await p.evaluate(() => document.activeElement.blur()); await p.waitForTimeout(200);
const pop = await p.locator('body').screenshot();

// Консоль: цвета из управляющих последовательностей переводятся в разметку.
const ansi = (text) => { let style = {}; const esc = (s) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;'); let out = '';
  for (const part of text.split(/(\x1b\[[0-9;]*m)/)) { const m = /^\x1b\[([0-9;]*)m$/.exec(part);
    if (!m) { if (part) out += `<span style="${Object.entries(style).map(([k, v]) => `${k}:${v}`).join(';')}">${esc(part)}</span>`; continue; }
    const c = (m[1] || '0').split(';').map(Number);
    for (let i = 0; i < c.length; i++) { if (c[i] === 0) style = {}; else if (c[i] === 1) style['font-weight'] = 700; else if ((c[i] === 38 || c[i] === 48) && c[i + 1] === 2) { style[c[i] === 38 ? 'color' : 'background'] = `rgb(${c.slice(i + 2, i + 5)})`; i += 4; } } }
  return out; };
const list = ansi(fs.readFileSync(`${W}/list.ansi`, 'utf8'));

const page = await ctx.newPage();
const shot = async (name, width, height, body) => {
  await page.setViewportSize({ width, height });
  await page.setContent(`<!doctype html><meta charset=utf-8><style>
  *{box-sizing:border-box} body{margin:0;width:${width}px;height:${height}px;position:relative;overflow:hidden;font-family:"Segoe UI",system-ui,sans-serif;background:radial-gradient(120% 130% at 15% 0%,#2f8a6a 0%,#1f6b52 38%,#123f31 100%)}
  .w{position:absolute;border-radius:12px;overflow:hidden;box-shadow:0 30px 70px rgb(0 0 0/.42),0 0 0 1px rgb(0 0 0/.18);background:#fff} .w img{display:block;width:100%}
  .bar{height:34px;display:flex;align-items:center;gap:8px;padding:0 12px;background:#eef1ef;color:#1b1f24;font-size:13px} .bar img{width:16px;height:16px;display:inline} .bar i{margin-left:auto;display:flex;gap:20px;font-style:normal;color:#5b6470}
  .dark .bar{background:#1b211e;color:#d3dcd5} .dark{background:#111614} pre{margin:0;padding:14px 16px;font:14px/18px "Cascadia Mono",Consolas,"DejaVu Sans Mono",monospace;color:#d3dcd5}
  </style>${body}`);
  await page.waitForTimeout(200); await page.screenshot({ path: `${OUT}/${name}-${lang}.png` });
};
const icon = data(fs.readFileSync(`${process.env.SEIF}/assets/seif-32.png`)), name = lang === 'ru' ? 'Сейф' : 'Seif';
const bar = (t) => `<div class=bar><img src="${icon}">${t}<i><span>—</span><span>▢</span><span>✕</span></i></div>`;
const wnd = (x, y, s = 980) => `<div class=w style="left:${x}px;top:${y}px;width:${s}px">${bar(name)}<img src="${data(win)}"></div>`;
const popup = (x, y) => `<div class=w style="left:${x}px;top:${y}px;width:380px"><img src="${data(pop)}"></div>`;
await shot('hero', 1420, 770, wnd(48, 44) + popup(994, 205));
await shot('console', 1020, 556, `<div class="w dark" style="left:36px;top:40px;width:948px">${bar('seif')}<pre>${list}</pre></div>`);
await ctx.close(); host.kill(); process.exit(0);
