import { createRequire } from 'module'; import fs from 'fs'; import { spawnSync } from 'child_process';
const { chromium } = createRequire(process.env.PLAYWRIGHT_FROM + '/')('playwright-core');
const S = import.meta.dirname, ID = 'gmmcfifckelcfdcngcamkcjehdhcecof', ext = S + '/ext-d', prof = S + '/prof-d', U = `chrome-extension://${ID}/`, MP = 'длинный мастер пароль';
for (const d of [ext, prof]) fs.rmSync(d, { recursive: true, force: true });
fs.cpSync(process.env.SEIF + '/dist/chrome/extension', ext, { recursive: true });
const m = JSON.parse(fs.readFileSync(ext + '/manifest.json')); m.host_permissions = ['http://localhost/*']; fs.writeFileSync(ext + '/manifest.json', JSON.stringify(m));
let fails = 0; const ok = (n, c, x = '') => { if (!c) fails++; console.log(`d ${c ? 'ok  ' : 'FAIL'} ${n} ${x}`); };
const env = { ...process.env }; delete env.WAYLAND_DISPLAY;
const launch = () => chromium.launchPersistentContext(prof, { headless: false, executablePath: process.env.CHROMIUM, env, args: [`--disable-extensions-except=${ext}`, `--load-extension=${ext}`, '--no-sandbox', '--ozone-platform=x11'] });
fs.mkdirSync(prof + '/NativeMessagingHosts', { recursive: true }); { const h = JSON.parse(fs.readFileSync(process.env.SEIF + '/dist/chrome/by.seif.host.json')); h.path = S + '/app3/seif'; fs.writeFileSync(prof + '/NativeMessagingHosts/by.seif.host.json', JSON.stringify(h)); }
let ctx = await launch(); ctx.setDefaultTimeout(15000); const errs = [];
const page = async (u) => { const p = await ctx.newPage(); p.on('pageerror', e => errs.push(e.message)); p.on('console', c => c.type() === 'error' && errs.push(c.text()));
  await p.addInitScript(() => { const q = chrome.tabs?.query.bind(chrome.tabs); if (q) chrome.tabs.query = async () => (await q({})).filter(t => t.url?.startsWith('http://localhost')); });
  await p.goto(U + u); return p; };
const has = (p, sel, re) => p.waitForFunction(([s, r]) => new RegExp(r).test(document.querySelector(s)?.textContent ?? ''), [sel, re]).then(() => true, async () => { console.log('  was:', await p.textContent(sel).catch(() => '-')); return false; });

const db = S + '/app3/notes.dat';
const other = (...reqs) => { const input = Buffer.concat([{ id: 0, op: 'unlock', password: MP }, ...reqs].flatMap(r => { const b = Buffer.from(JSON.stringify(r)), l = Buffer.alloc(4); l.writeUInt32LE(b.length); return [l, b]; }));
  const o = spawnSync(S + '/app3/seif', ['chrome-extension://gmmcfifckelcfdcngcamkcjehdhcecof/'], { input }).stdout; const r = []; for (let i = 0; i < o.length;) { const n = o.readUInt32LE(i); r.push(JSON.parse(o.subarray(i + 4, i + 4 + n))); i += 4 + n; } return r.slice(1); };
try {
  const site = await ctx.newPage(); await site.goto('http://localhost:8791/login');
  const s = await page('setup.html'); ok('setup says no vault', await has(s, '#current', 'Базы ещё нет.*app3/notes.dat'));
  await s.fill('#pw1', 'short'); await s.fill('#pw2', 'short'); await s.click('#create button'); ok('short master refused', await has(s, '#create-status', 'не меньше 12'));
  await s.fill('#pw1', MP); await s.fill('#pw2', MP + 'x'); await s.click('#create button'); ok('mismatch refused', await has(s, '#create-status', 'не совпадают'));
  await s.fill('#pw1', MP); await s.fill('#pw2', MP); await s.click('#create button'); ok('created', await has(s, '#create-status', 'База создана')); ok('file on disk', fs.readFileSync(db).subarray(0, 4).toString() === 'SEIF');
  { const z = await page('popup.html'); await z.waitForSelector('#empty:visible'); ok('empty popup', await z.textContent('#first') === 'Добавить localhost' && await z.isHidden('#here')); await z.close(); }
  await s.setInputFiles('#csv', S + '/kp.csv'); await s.click('#import button'); ok('keepassxc import', await has(s, '#import-status', 'Добавлено: 2')); ok('totp warning', await has(s, '#warnings', 'TOTP'));
  await s.setInputFiles('#csv', S + '/ch.csv'); await s.click('#import button'); ok('chrome import', await has(s, '#import-status', 'Добавлено: 1, пропущено повторов: 1')); ok('password differs warning', await has(s, '#warnings', 'другой'));
  await s.screenshot({ path: S + '/setup-b.png', fullPage: true });
  await s.goto(U + 'about.html'); ok('about version', await has(s, '#version', '[0-9]') && await s.textContent('#version') === fs.readFileSync(process.env.SEIF + '/VERSION', 'utf8').trim() && await s.getAttribute('a', 'href') === 'https://github.com/marchenkovma/seif'); await s.goto(U + 'setup.html'); await has(s, '#current', '^База: '); ok('create hidden when vault exists', await s.isHidden('#create-section'));
  let e = await page('edit.html?url=http%3A%2F%2Flocalhost%3A8791&title=localhost'); ok('prefilled', await e.inputValue('#url') === 'http://localhost:8791'); await e.click('#generate'); ok('20 chars', (await e.inputValue('#password')).length === 20); await e.fill('#username', 'petrov'); await e.fill('#password', 'pw-новый'); await e.click('text=Сохранить'); ok('added from browser', await has(e, '#heading', 'Сохранено')); await e.close();
  let r = other({ id: 1, op: 'list' }); ok('on disk', r[0].total === 4); const id = r[0].items.find(x => x.title === 'localhost').id;
  // другая программа добавила запись — видно без переоткрытия
  other({ id: 1, op: 'save', data: { title: 'снаружи' } });
  let p = await page('popup.html'); ok('external change visible', await has(p, '#status', 'Записей: 5'));
  ok('site entries on top', (await p.textContent('#here-title')) === 'Для localhost' && await p.locator('#matches li').count() + await p.locator('#list li').count() === 5 && await p.isVisible('#rest')); await p.fill('#query', 'почта'); ok('popup search by folder', await has(p, '#status', 'Записей: 1')); await p.setViewportSize({ width: 380, height: 420 }); await p.screenshot({ path: S + '/popup-d.png' }); await p.fill('#query', ''); await has(p, '#status', 'Записей: 5');
  await p.locator('li', { hasText: 'petrov' }).getByText('Заполнить').click(); await has(p, '#status', 'Логин и пароль'); ok('fill', await site.inputValue('#p') === 'pw-новый'); await p.close();
  // одну запись правят в двух местах
  e = await page('edit.html?id=' + id); await e.waitForSelector('#form:visible'); const g = other({ id: 1, op: 'get', entry: id })[0].data; other({ id: 1, op: 'save', data: { ...g, notes: 'чужое' } });
  await e.fill('#notes', 'моё'); await e.click('text=Сохранить'); ok('same-entry conflict', await has(e, '#status', 'в другом окне')); ok('foreign edit kept', other({ id: 1, op: 'get', entry: id })[0].data.notes === 'чужое');
  await e.evaluate(() => { window.onbeforeunload = null; }); await e.close({ runBeforeUnload: false });
  e = await page('edit.html?id=' + id); await e.waitForSelector('#form:visible'); await e.fill('#username', 'x'); await e.click('text=Сохранить'); ok('edit after reload', await has(e, '#heading', 'Сохранено')); await e.close();
  // база закрылась во время правки: введённое остаётся
  e = await page('edit.html?id=' + id); await e.waitForSelector('#form:visible'); await e.fill('#username', 'typed'); p = await page('popup.html'); await has(p, '#status', 'Записей: 5'); await p.click('#lock'); await p.waitForTimeout(500);
  await e.click('text=Сохранить'); ok('locked while editing', await has(e, '#status', 'База закрыта') && await e.inputValue('#username') === 'typed');
  await p.fill('#master', MP); await p.press('#master', 'Enter'); ok('reopened', await has(p, '#status', 'Записей: 5')); await p.close(); await e.evaluate(() => { window.onbeforeunload = null; }); await e.close({ runBeforeUnload: false });
  e = await page('edit.html?id=' + id); await e.waitForSelector('#form:visible'); await e.click('#delete'); await e.click('#delete'); ok('deleted', await has(e, '#heading', 'Удалено') && other({ id: 1, op: 'list' })[0].total === 4); ok('.bak exists', fs.existsSync(db + '.bak'));
} catch (e) { ok('no exception', false, e.message); }
ok('no page errors', !errs.length, errs.join(' | ')); await ctx.close(); process.exit(fails ? 1 : 0);
