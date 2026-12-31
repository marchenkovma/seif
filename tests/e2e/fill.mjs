import { createRequire } from 'module'; import fs from 'fs'; import http from 'http'; import { execSync } from 'child_process';
const { chromium } = createRequire(process.env.PLAYWRIGHT_FROM + '/')('playwright-core');
const S = import.meta.dirname, V = process.argv[2], A = V === 'a', PORT = 8791 + (A ? 0 : 0), HP = A ? 8791 : 8791;
const host = process.argv[3]; // ip for listening
const ID = A ? 'dcjclnkbgndalkncdikjnelnoabbldne' : 'baogiofdhfdpegpjfaoehlgcpcijlnbj';
const ext = `${S}/ext-${V}`, prof = `${S}/prof-${V}`, clipf = `${S}/clip-${V}`;
for (const d of [ext, prof]) fs.rmSync(d, { recursive: true, force: true });
fs.rmSync(clipf, { force: true });
fs.cpSync(`${process.env.SEIF}/dist/variant-${V}/extension`, ext, { recursive: true });
const m = JSON.parse(fs.readFileSync(ext + '/manifest.json')); m.host_permissions = ['http://localhost/*', 'http://127.0.0.1/*']; fs.writeFileSync(ext + '/manifest.json', JSON.stringify(m));
if (A) { let o = fs.readFileSync(ext + '/offscreen.js', 'utf8'); o = o.replace('5 * 60_000', '9_000').replace('20_000', '3_000').replace('), 5000)', '), 500)'); fs.writeFileSync(ext + '/offscreen.js', o); }
let fails = 0; const ok = (n, c, x = '') => { if (!c) fails++; console.log(`${V} ${c ? 'ok  ' : 'FAIL'} ${n} ${x}`); };
const env = { ...process.env, PATH: `${S}/bin:${process.env.PATH}`, FAKECLIP: clipf };
delete env.WAYLAND_DISPLAY;
const hostsDir = prof + '/NativeMessagingHosts';
const ctx = await chromium.launchPersistentContext(prof, { headless: false, executablePath: process.env.CHROMIUM, env, args: [`--disable-extensions-except=${ext}`, `--load-extension=${ext}`, '--no-sandbox', '--ozone-platform=x11'] });
ctx.setDefaultTimeout(20000);
const errs = [];
const site = await ctx.newPage(); await site.goto('http://localhost:8791/login');
const popup = async (prefix = 'http://localhost') => { const p = await ctx.newPage(); p.on('pageerror', e => errs.push(e.message)); p.on('console', c => c.type() === 'error' && errs.push(c.text()));
  await p.addInitScript((prefix) => { const q = chrome.tabs?.query.bind(chrome.tabs); if (q) chrome.tabs.query = async () => (await q({})).filter(t => t.url?.startsWith(prefix)); }, prefix);
  await p.goto(`chrome-extension://${ID}/popup.html`); return p; };
const status = (p, re) => p.waitForFunction((s) => new RegExp(s).test(document.getElementById('status').textContent), re).then(() => true, async () => { console.log('  status was:', await p.textContent('#status')); return false; });
const unlock = async (p, pw) => { await p.fill('#master', pw); await p.press('#master', 'Enter'); };
try {
  if (A) {
    const s = await ctx.newPage(); await s.goto(`chrome-extension://${ID}/setup.html`);
    await s.setInputFiles('#file', S + '/real.dat'); await s.click('#load button'); await s.waitForTimeout(700);
    ok('loaded', (await s.textContent('#load-status')).includes('База загружена')); await s.close();
  } else {
    const p = await popup(); ok('missing host explained', await status(p, 'install.cmd')); await p.close();
    fs.mkdirSync(hostsDir, { recursive: true });
    const h = JSON.parse(fs.readFileSync(process.env.SEIF + '/dist/variant-b/by.seif.host.json')); h.path = S + '/app/seif'; fs.writeFileSync(hostsDir + '/by.seif.host.json', JSON.stringify(h));
  }
  let p = await popup(); await p.waitForSelector('#unlock:visible');
  await unlock(p, 'wrong password!'); ok('wrong password rejected', await status(p, 'неверный'));
  let t = Date.now(); await unlock(p, 'test master pass'); ok('unlock', await status(p, 'Записей: 3')); console.log(`${V} unlock ms`, Date.now() - t);
  const first = await p.locator('li').first().innerText();
  ok('match first', first.includes('Тестовый вход') && first.includes('Заполнить')); ok('one fill button', await p.getByText('Заполнить', { exact: true }).count() === 1);
  const html = await p.content(); ok('no secrets in popup', !/Pw-|note-secret/.test(html));
  await p.screenshot({ path: `${S}/shot-${V}.png` });
  await p.getByText('Заполнить', { exact: true }).click(); ok('fill reported', await status(p, 'Логин и пароль'));
  const v = await site.evaluate(() => [...document.querySelectorAll('input')].map(i => [i.id, i.value])); const o = Object.fromEntries(v);
  ok('fields filled', o.u === 'ivanov' && o.p === 'Pw-one#1' && !o.hid && !o.np && !o.other, JSON.stringify(o)); ok('events fired', await site.evaluate(() => window.ev === 'Pw-one#1'));
  ok('iframe untouched', await site.frames()[1].evaluate(() => document.querySelector('input').value === ''));
  await site.goto('http://localhost:8791/step1'); await p.getByText('Заполнить', { exact: true }).click(); ok('two-step login', await status(p, 'Заполнен логин') && await site.inputValue('#email') === 'ivanov');
  await p.fill('#query', 'postg'); ok('search', await status(p, 'Записей: 1'));
  await p.bringToFront(); await p.press('#query', 'Enter'); ok('copy reported', await status(p, 'Пароль скопирован'));
  if (A) {
    ok('clipboard set', await p.evaluate(() => navigator.clipboard.readText()) === 'Pw-two#2');
    await p.waitForTimeout(4000); ok('clipboard cleared', (await p.evaluate(() => navigator.clipboard.readText())).trim() === '');
    await p.press('#query', 'Enter'); await status(p, 'Пароль скопирован'); await p.evaluate(() => navigator.clipboard.writeText('mine')); await p.waitForTimeout(4000);
    ok('newer clipboard kept', await p.evaluate(() => navigator.clipboard.readText()) === 'mine');
  } else { ok('clipboard set by host', fs.readFileSync(clipf, 'utf8') === 'Pw-two#2'); }
  await p.close(); p = await popup(); ok('stays unlocked after reopen', await status(p, 'Записей: 3')); await p.close();
  await site.goto('http://127.0.0.1:8791/login'); p = await popup('http://127.0.0.1'); await status(p, 'Записей: 3'); ok('other host: no fill', await p.getByText('Заполнить', { exact: true }).count() === 0); await p.close();
  p = await popup('http://127.0.0.1');
  const alive = async () => A ? p.evaluate(async () => (await chrome.runtime.getContexts({ contextTypes: ['OFFSCREEN_DOCUMENT'] })).length) : +execSync(`pgrep -fc '^${S}/app/seif chrome-extension' || true`).toString();
  ok('core alive before lock', await alive() === 1);
  if (A) { await p.waitForTimeout(10500); ok('auto-lock closes core', await alive() === 0); await p.reload(); await unlock(p, 'test master pass'); await status(p, 'Записей: 3'); }
  await p.click('#lock'); await p.waitForTimeout(1000); ok('lock closes core', await alive() === 0);
  if (!A) ok('host cleared clipboard on exit', fs.readFileSync(clipf, 'utf8') === '');
  await unlock(p, 'test master pass'); ok('unlock again', await status(p, 'Записей: 3'));
} catch (e) { ok('no exception', false, e.message); }
ok('no page errors', !errs.length, errs.join(' | '));
await ctx.close(); process.exit(fails ? 1 : 0);
