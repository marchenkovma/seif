import { createRequire } from 'module'; import fs from 'fs'; import { spawnSync } from 'child_process';
const { chromium } = createRequire(process.env.PLAYWRIGHT_FROM + '/')('playwright-core');
const S = import.meta.dirname, ID = 'dcjclnkbgndalkncdikjnelnoabbldne', ext = S + '/ext-c', prof = S + '/prof-c', U = `chrome-extension://${ID}/`, MP = 'длинный мастер пароль';
for (const d of [ext, prof]) fs.rmSync(d, { recursive: true, force: true });
fs.cpSync(process.env.SEIF + '/dist/variant-a/extension', ext, { recursive: true });
const m = JSON.parse(fs.readFileSync(ext + '/manifest.json')); m.host_permissions = ['http://localhost/*']; fs.writeFileSync(ext + '/manifest.json', JSON.stringify(m));
let fails = 0; const ok = (n, c, x = '') => { if (!c) fails++; console.log(`c ${c ? 'ok  ' : 'FAIL'} ${n} ${x}`); };
const env = { ...process.env }; delete env.WAYLAND_DISPLAY;
const launch = () => chromium.launchPersistentContext(prof, { headless: false, executablePath: process.env.CHROMIUM, env, args: [`--disable-extensions-except=${ext}`, `--load-extension=${ext}`, '--no-sandbox', '--ozone-platform=x11'] });
let ctx = await launch(); ctx.setDefaultTimeout(15000); const errs = [];
const page = async (u) => { const p = await ctx.newPage(); p.on('pageerror', e => errs.push(e.message)); p.on('console', c => c.type() === 'error' && errs.push(c.text()));
  await p.addInitScript(() => { const q = chrome.tabs?.query.bind(chrome.tabs); if (q) chrome.tabs.query = async () => (await q({})).filter(t => t.url?.startsWith('http://localhost'));
    window.showSaveFilePicker = async (o) => { window.asked = o.suggestedName; return (await navigator.storage.getDirectory()).getFileHandle(o.suggestedName.endsWith('.bak') ? 'x.bak' : 'k7x2.dat', { create: true }); }; });
  await p.goto(U + u); return p; };
const has = (p, sel, re) => p.waitForFunction(([s, r]) => new RegExp(r).test(document.querySelector(s)?.textContent ?? ''), [sel, re]).then(() => true, async () => { console.log('  was:', await p.textContent(sel).catch(() => '-')); return false; });
const file = (p, n) => p.evaluate(async (n) => { if (!n) return [...await (await import('./storage.js')).load('vault')]; const f = await (await (await navigator.storage.getDirectory()).getFileHandle(n)).getFile(); return [...new Uint8Array(await f.arrayBuffer())]; }, n).then(a => Buffer.from(a));
const native = (bytes, ...reqs) => { fs.writeFileSync(S + '/app2/notes.dat', bytes); const input = Buffer.concat(reqs.flatMap(r => { const b = Buffer.from(JSON.stringify(r)), l = Buffer.alloc(4); l.writeUInt32LE(b.length); return [l, b]; }));
  const o = spawnSync(S + '/app2/seif', ['chrome-extension://baogiofdhfdpegpjfaoehlgcpcijlnbj/'], { input }).stdout; const r = []; for (let i = 0; i < o.length;) { const n = o.readUInt32LE(i); r.push(JSON.parse(o.subarray(i + 4, i + 4 + n))); i += 4 + n; } return r; };
try {
  const site = await ctx.newPage(); await site.goto('http://localhost:8791/login');
  const s = await page('setup.html');
  ok('import while closed refused', await (async () => { await s.setInputFiles('#csv', S + '/t.csv'); await s.click('#import button'); return has(s, '#import-status', 'База закрыта'); })());
  await s.fill('#pw1', 'short'); await s.fill('#pw2', 'short'); await s.click('#create button'); ok('short master refused', await has(s, '#create-status', 'не меньше 12'));
  await s.fill('#pw1', MP); await s.fill('#pw2', MP + 'x'); await s.click('#create button'); ok('mismatch refused', await has(s, '#create-status', 'не совпадают'));
  await s.fill('#pw2', MP); await s.click('#create button'); ok('created', await has(s, '#create-status', 'База создана'));
  ok('file is a vault', (await file(s)).subarray(0, 4).toString() === 'SEIF'); await s.screenshot({ path: S + '/setup.png', fullPage: true });
  await s.setInputFiles('#csv', S + '/t.csv'); await s.click('#import button'); ok('imported', await has(s, '#import-status', 'Добавлено: 3, пропущено повторов: 0'));
  await s.setInputFiles('#csv', S + '/t.csv'); await s.click('#import button'); ok('reimport skips', await has(s, '#import-status', 'Добавлено: 0, пропущено повторов: 3'));
  let p = await page('popup.html'); ok('popup sees 3', await has(p, '#status', 'Записей: 3')); await p.setViewportSize({ width: 380, height: 500 }); await p.screenshot({ path: S + '/popup.png' }); await p.close();
  const add = async () => { const e = await page('edit.html?url=http%3A%2F%2Flocalhost%3A8791&title=localhost'); return e; };
  let e = await add(); ok('prefilled', await e.inputValue('#url') === 'http://localhost:8791'); await e.fill('#title', 'Новая <b>'); await e.fill('#username', 'petrov'); await e.click('#generate'); ok('generated', await has(e, '#status', 'не сохранён'));
  const pw = await e.inputValue('#password'); ok('20 chars', pw.length === 20); await e.fill('#notes', 'строка 1\nстрока 2'); await e.screenshot({ path: S + '/edit.png', fullPage: true });
  await e.click('text=Сохранить'); ok('saved', await has(e, '#heading', 'Сохранено')); await e.close();
  let r = native(await file(s), { id: 1, op: 'unlock', password: MP }, { id: 2, op: 'list', query: 'новая' }, { id: 3, op: 'list' });
  ok('seif.exe core reads file', r[2]?.total === 4 && r[1].items[0].title === 'Новая <b>'); const eid = r[1].items[0].id;
  r = native(await file(s), { id: 1, op: 'unlock', password: MP }, { id: 2, op: 'fill', entry: eid, tabUrl: 'http://localhost:8791/' }); ok('password on disk', r[1].password === pw);
  e = await page('edit.html?id=' + eid); await e.waitForSelector('#form:visible'); ok('edit loads entry', await e.inputValue('#password') === pw && await e.inputValue('#notes') === 'строка 1\nстрока 2');
  await e.fill('#username', 'sidorov'); await e.click('text=Сохранить'); ok('edit saved', await has(e, '#heading', 'Сохранено')); await e.close();
  e = await page('edit.html?id=' + eid); await e.waitForSelector('#form:visible'); ok('edit persisted', await e.inputValue('#username') === 'sidorov');
  // блокировка во время правки
  await e.fill('#username', 'typed'); p = await page('popup.html'); await has(p, '#status', 'Записей: 4'); await p.click('#lock'); await p.waitForTimeout(500);
  await e.click('text=Сохранить'); ok('locked while editing', await has(e, '#status', 'База закрыта') && await e.inputValue('#username') === 'typed');
  await p.fill('#master', MP); await p.press('#master', 'Enter'); ok('reopened', await has(p, '#status', 'Записей: 4')); await p.close();
  await e.click('#delete'); ok('delete asks', await e.textContent('#delete') === 'Точно удалить?'); await e.click('#delete'); ok('deleted', await has(e, '#heading', 'Удалено')); await e.close();
  r = native(await file(s), { id: 1, op: 'unlock', password: MP }, { id: 2, op: 'list' }); ok('delete on disk', r[1].total === 3);
  await s.reload(); await s.click('#backup'); ok('backup saved', await has(s, '#status', 'Предыдущая версия')); r = native(await file(s, 'x.bak'), { id: 1, op: 'unlock', password: MP }, { id: 2, op: 'list' }); ok('backup has deleted entry', r[1].total === 4);

  // замена базы и копии
  await s.reload(); ok('dirty shown', await has(s, '#current', 'были изменения'));
  await s.setInputFiles('#file', S + '/real.dat'); await s.click('#load button'); ok('replace blocked without copy', await has(s, '#load-status', 'Сначала сохраните копию'));
  const before = await file(s); await s.click('#copy'); ok('copy saved', await has(s, '#status', 'Копия сохранена')); ok('copy is identical', (await file(s, 'k7x2.dat')).equals(before)); ok('copy marked', await has(s, '#current', 'актуальна'));
  await s.screenshot({ path: S + '/setup.png', fullPage: true });
  await s.setInputFiles('#file', S + '/t.csv'); await s.click('#load button'); ok('non-vault refused', await has(s, '#load-status', 'не файл базы'));
  // перезапуск Chrome, вкладок расширения нет
  await ctx.close(); ctx = await launch(); ctx.setDefaultTimeout(15000);
  await (await ctx.newPage()).goto('http://localhost:8791/login'); p = await page('popup.html'); await p.fill('#master', MP); await p.press('#master', 'Enter');
  ok('after restart opens', await has(p, '#status', 'Записей: 3')); ok('no reminder when copied', await p.isHidden('#copy'));
  let id0 = await p.evaluate(async () => (await (await import('./backend.js')).call({ op: 'list' })).items[0].id); await p.close();
  e = await page('edit.html?id=' + id0); await e.waitForSelector('#form:visible'); await e.fill('#notes', 'after restart'); await e.click('text=Сохранить'); ok('after restart saves', await has(e, '#heading', 'Сохранено')); await e.close();
  p = await page('popup.html'); await has(p, '#status', 'Записей: 3'); ok('reminder shown', await p.isVisible('#copy')); await p.setViewportSize({ width: 380, height: 420 }); await p.screenshot({ path: S + '/popup.png' }); await p.close();
  const s2 = await page('setup.html'); await s2.click('#copy'); await has(s2, '#status', 'Копия сохранена');
  await s2.setInputFiles('#file', S + '/real.dat'); await s2.click('#load button'); ok('replace asks', await has(s2, '#load-status', 'ещё раз')); await s2.click('#load button'); ok('replaced', await has(s2, '#load-status', 'База загружена')); await s2.close();
  p = await page('popup.html'); await p.fill('#master', MP); await p.press('#master', 'Enter'); ok('old master refused', await has(p, '#status', 'неверный')); await p.fill('#master', 'test master pass'); await p.press('#master', 'Enter'); ok('loaded base opens', await has(p, '#status', 'Записей: 3'));
} catch (e) { ok('no exception', false, e.message); }
ok('no page errors', !errs.length, errs.join(' | ')); await ctx.close(); process.exit(fails ? 1 : 0);
