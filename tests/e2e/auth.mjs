// Вход через окошко браузера (HTTP Basic) и сочетание клавиш. manifest.json
// не меняется: доступ к сайту выдаётся настоящим запросом Chrome, а клавиши
// нажимает keys.py.
import { createRequire } from 'module'; import fs from 'fs'; import { execFileSync, spawnSync } from 'child_process';
const { chromium } = createRequire(process.env.PLAYWRIGHT_FROM + '/')('playwright-core');
const S = import.meta.dirname, ID = 'baogiofdhfdpegpjfaoehlgcpcijlnbj', ext = `${process.env.SEIF}/dist/variant-b/extension`, prof = S + '/prof-h', MP = 'test master pass';
let fails = 0; const ok = (n, c, x = '') => { if (!c) fails++; console.log(`h ${c ? 'ok  ' : 'FAIL'} ${n} ${c ? '' : x}`); };
const sleep = (n) => new Promise((r) => setTimeout(r, n));
const until = async (f, ms = 8000) => { for (const end = Date.now() + ms; Date.now() < end; await sleep(100)) { const v = await f().catch(() => null); if (v) return v; } return null; };
const keys = (...a) => execFileSync('python3', ['-I', S + '/keys.py', ...a]);
fs.mkdirSync(prof + '/NativeMessagingHosts', { recursive: true });
const h = JSON.parse(fs.readFileSync(process.env.SEIF + '/dist/variant-b/by.seif.host.json')); h.path = S + '/app5/seif'; fs.writeFileSync(prof + '/NativeMessagingHosts/by.seif.host.json', JSON.stringify(h));
fs.copyFileSync(S + '/real.dat', S + '/app5/notes.dat');
const host = (...reqs) => { const input = Buffer.concat(reqs.flatMap((r) => { const b = Buffer.from(JSON.stringify(r)), l = Buffer.alloc(4); l.writeUInt32LE(b.length); return [l, b]; })); const o = spawnSync(S + '/app5/seif', [`chrome-extension://${ID}/`], { input }).stdout, r = []; for (let i = 0; i < o.length;) { const n = o.readUInt32LE(i); r.push(JSON.parse(o.subarray(i + 4, i + 4 + n))); i += 4 + n; } return r; };
const env = { ...process.env, PATH: `${S}/bin:${process.env.PATH}`, FAKECLIP: S + '/clip-h' }; delete env.WAYLAND_DISPLAY;
const start = () => chromium.launchPersistentContext(prof, { headless: false, viewport: null, executablePath: process.env.CHROMIUM, env, args: [`--disable-extensions-except=${ext}`, `--load-extension=${ext}`, '--no-sandbox', '--ozone-platform=x11', '--remote-debugging-port=9339', '--window-position=0,0', '--window-size=1000,700'] });
let ctx = await start(); ctx.setDefaultTimeout(10000);
const U = 'http://localhost:8791', errs = [];
const log = async () => (await fetch(U + '/log')).json();
const watch = (p) => { p.on('pageerror', (e) => errs.push(e.message)); return p; };
const find = (name) => until(async () => ctx.pages().find((p) => p.url().includes(`/${name}.html`)));
const open = async (path) => { const p = watch(await ctx.newPage()); await p.goto(`chrome-extension://${ID}/${path}`); return p; };
// Переход не ждём: пока открыто окошко браузера, он не заканчивается.
const visit = async (site, path) => { site.goto(path.startsWith('http') ? path : U + path).catch(() => {}); await sleep(800); };
const welcome = (site) => until(async () => (await site.textContent('h1', { timeout: 300 })) === 'welcome');
try {
  let s = await open('setup.html'); const sw = ctx.serviceWorkers()[0] ?? await ctx.waitForEvent('serviceworker');
  ok('shortcut assigned', (await s.textContent('#shortcut')).startsWith('Ctrl+Shift+Y заполняет'), await s.textContent('#shortcut'));
  ok('no sites yet', (await s.textContent('#sites-note')).startsWith('Сейф может сам'));
  const send = (req) => s.evaluate((r) => chrome.runtime.sendMessage(r), req);

  // Без доступа к сайту расширение молчит.
  let site = await ctx.newPage(); await log(); await send({ op: 'unlock', password: MP });
  await visit(site, '/basic1/a'); ok('no access: no password sent', !(await log()).length); ok('no access: no window', !ctx.pages().some((p) => p.url().includes('login.html')));

  // Весь путь пользователя: поверх окошка браузера открыть Сейф и выдать доступ.
  // Окна расширения Playwright не видит, поэтому к нему отдельное соединение.
  await site.bringToFront(); keys('ctrl+shift+y');
  const target = await until(async () => (await (await fetch('http://127.0.0.1:9339/json')).json()).find((x) => x.url.endsWith('/popup.html'))); ok('popup opens over the browser window', target);
  const ws = new WebSocket(target.webSocketDebuggerUrl); await new Promise((r) => { ws.onopen = r; }); let n = 0;
  const inPopup = (expression) => new Promise((r) => { const id = ++n; ws.addEventListener('message', (m) => { const d = JSON.parse(m.data); if (d.id === id) r(d.result?.result?.value); }); ws.send(JSON.stringify({ id, method: 'Runtime.evaluate', params: { expression, userGesture: true, returnByValue: true } })); });
  ok('offer shown', await until(() => inPopup("!document.getElementById('auto').hidden && document.getElementById('auto').textContent.includes('Входить автоматически')")));
  await log(); await inPopup("void document.querySelector('#auto button').click()"); await sleep(1200); keys('tab', 'enter');
  ok('access granted for this port only', await until(() => s.evaluate(async () => (await chrome.permissions.getAll()).origins.filter((o) => !o.includes('seif.invalid')).join() === 'http://localhost:8791/*')), JSON.stringify(await s.evaluate(() => chrome.permissions.getAll())));
  ok('page reloaded and signed in', await welcome(site)); ws.close();

  await log(); await visit(site, '/basic2/a'); ok('signed in automatically', await welcome(site)); const sent = await log(); ok('password sent once', sent.join() === 'localhost:8791/basic2/a ivanov:Pw-one#1', sent.join());
  ok('setup lists the site', await until(async () => (await s.textContent('#sites')).includes('http://localhost:8791')));

  // Другой порт и картинка с защищённого адреса пароля не получают.
  await visit(site, 'http://localhost:8792/basic/a'); ok('other port: nothing sent', !(await log()).length);
  await visit(site, '/img'); ok('image: nothing sent', !(await log()).length);

  // База закрыта: окно с мастер-паролем.
  await send({ op: 'lock' }); await visit(site, '/basicx/a'); let w = await find('login'); ok('locked: window opened', w);
  ok('window names the site', await until(async () => (await w.textContent('#site')).includes('localhost:8791')));
  await w.screenshot({ path: S + '/login.png' });
  await w.fill('#master', 'wrong password'); await w.press('#master', 'Enter'); ok('wrong master explained', await until(async () => (await w.textContent('#status')).includes('неверный')));
  await w.fill('#master', MP); await w.press('#master', 'Enter'); ok('unlocked and signed in', await welcome(site)); ok('window closed', await until(async () => w.isClosed()));

  // Закрыли окно — остаётся обычное окошко Chrome.
  await send({ op: 'lock' }); await log(); await visit(site, '/basicy/a'); w = await find('login'); ok('window again', w); await w.click('#manual').catch(() => {}); await sleep(800);
  ok('manual: nothing sent, no new window', !(await log()).length && !ctx.pages().some((p) => p.url().includes('login.html')));
  // Ушли со страницы — окно закрывается само.
  await visit(site, '/basicz/a'); w = await find('login'); ok('window for the next page', w); await visit(site, '/step1'); ok('left the page: window closed', await until(async () => w.isClosed()));

  // Две записи — выбор; неверный пароль — одна попытка, без повторов.
  await send({ op: 'unlock', password: MP });
  host({ id: 1, op: 'unlock', password: MP }, { id: 2, op: 'save', data: { title: 'Второй', username: 'petrov', password: 'bad', url: 'http://localhost:8791', folder: '', notes: '' } });
  await log(); await visit(site, '/basicv/a'); w = await find('login'); ok('two entries: choice', w && await until(async () => await w.locator('#list button').count() === 2));
  await w.screenshot({ path: S + '/choice.png' });
  await w.getByText('petrov').click(); await sleep(2000); const bad = await log(); ok('wrong password sent once', bad.length === 1 && bad[0].endsWith('petrov:bad'), bad.join()); ok('no window after refusal', !ctx.pages().some((p) => p.url().includes('login.html')));
  await visit(site, '/basicv/b'); w = await find('login'); await w.getByText('ivanov').click(); ok('chosen entry works', await welcome(site));

  // Сочетание клавиш.
  const id = host({ id: 1, op: 'unlock', password: MP }, { id: 2, op: 'list', query: 'petrov' })[1].items[0].id; host({ id: 1, op: 'unlock', password: MP }, { id: 2, op: 'delete', entry: id });
  const popups = () => sw.evaluate(async () => (await chrome.runtime.getContexts({ contextTypes: ['POPUP'] })).length);
  const press = async (path) => { await site.goto(U + path); await site.bringToFront(); await sleep(400); keys('ctrl+shift+y'); };
  await press('/login'); ok('shortcut fills the form', await until(async () => await site.inputValue('#p') === 'Pw-one#1' && await site.inputValue('#u') === 'ivanov')); ok('no popup needed', !(await popups()));
  await send({ op: 'lock' }); await press('/login'); ok('locked: popup opens', await until(popups)); ok('locked: nothing filled', await site.inputValue('#p') === '');

  // После перезапуска браузера доступ остаётся.
  await ctx.close(); ctx = await start(); ctx.setDefaultTimeout(10000); s = await open('setup.html'); site = await ctx.newPage();
  await send({ op: 'unlock', password: MP }); await visit(site, '/basicr/a'); ok('works after restart', await welcome(site));

  // Доступ отозвали.
  await send({ op: 'unlock', password: MP }); await s.bringToFront(); await s.click('#sites button'); ok('site removed', await until(async () => (await s.textContent('#sites')) === ''));
  await log(); await visit(site, '/basicq/a'); ok('revoked: nothing sent by the extension', !(await log()).some((l) => l.includes('/basicq')));
  await s.bringToFront(); await s.screenshot({ path: S + '/setup-h.png', fullPage: true });

  // Без доступа к сайтам Chrome не должен записывать расширению ошибок.
  const x = await ctx.newPage(); await x.goto('chrome://extensions');
  const found = await x.evaluate(async (id) => {
    const d = chrome.developerPrivate;
    await d.updateProfileConfiguration({ inDeveloperMode: true });
    await d.updateExtensionConfiguration({ extensionId: id, errorCollection: true });
    await d.reload(id, { failQuietly: true });
    await new Promise((r) => setTimeout(r, 2500));
    const e = await d.getExtensionInfo(id);
    return { state: e.state, errors: [...e.manifestErrors, ...e.runtimeErrors].map((m) => m.message) };
  }, ID);
  ok('no errors in chrome://extensions', found.state === 'ENABLED' && !found.errors.length, JSON.stringify(found));
} catch (e) { ok('no exception', false, e.stack); }
ok('no page errors', !errs.length, errs.join(' | '));
await ctx.close(); process.exit(fails ? 1 : 0);
