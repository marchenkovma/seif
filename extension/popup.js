import { t } from './i18n.js';
import { call, copy, openAbout, openEditor, openSetup, prepare } from './backend.js';
import { fillTab } from './fill.js';
import { pattern } from './site.js';

const $ = (id) => document.getElementById(id);
const [tab] = await chrome.tabs.query({ active: true, currentWindow: true });
const tabUrl = tab?.url ?? '';
const site = /^https?:/.test(tabUrl) ? new URL(tabUrl) : null;
let items = [];
let lastList = 0;

function say(text, error = false) {
  $('status').textContent = text;
  $('status').classList.toggle('error', error);
}

function show(unlocked) {
  $('unlock').hidden = unlocked;
  $('vault').hidden = !unlocked;
  $(unlocked ? 'query' : 'master').focus();
}

// run выполняет действие и показывает ошибку, если она была.
async function run(action) {
  try {
    await action();
  } catch (e) {
    say(e.message, true);
    if (e.locked) show(false);
  }
}

async function refresh() {
  const n = ++lastList;
  const r = await call({ op: 'list', query: $('query').value, tabUrl });
  if (n !== lastList) return; // уже пришёл ответ на более новый запрос
  items = r.items ?? [];
  // Записи для открытого сайта ядро ставит первыми.
  const rest = items.findIndex((it) => !it.match);
  const here = rest < 0 ? items : items.slice(0, rest);
  const others = items.slice(here.length);
  $('matches').replaceChildren(...here.map((it, i) => (i ? row(it) : card(it))));
  $('list').replaceChildren(...others.map(row));
  $('here').hidden = !here.length;
  $('rest').hidden = !here.length || !others.length;
  $('empty').hidden = Boolean((r.folders ?? []).length); // папок нет, только когда нет записей
  const total = r.total ?? 0;
  if (!$('empty').hidden) say('');
  else if (!total) say(t('list.no_match'));
  else say(total > items.length ? t('list.shown_of', items.length, total) : t('list.count', total));
}

// drawAuto предлагает отвечать на окошко входа, которое рисует сам Chrome.
// Нужно разрешение на этот сайт, см. auth.js в расширении с программой.
async function drawAuto() {
  const origin = pattern(tabUrl);
  if (!chrome.webRequest || !origin) return;
  const site = { origins: [origin] };
  const on = await chrome.permissions.contains(site);
  if (!on && !(items.some((it) => it.match) && await asksInWindow())) {
    $('auto').hidden = true;
    return;
  }
  $('auto').querySelector('span').textContent = on
    ? t('quick.site_on')
    : t('quick.offer');
  const button = $('auto').querySelector('button');
  button.textContent = on ? t('quick.disable') : t('quick.enable');
  // Разрешение Chrome спросит, только если вызвать его сразу по нажатию.
  button.onclick = () => run(async () => {
    await (on ? chrome.permissions.remove(site) : chrome.permissions.request(site));
    await drawAuto();
  });
  $('auto').hidden = false;
}

// Пока окошко открыто, страницы под ним нет. Если его закрыть, остаётся ответ 401.
async function asksInWindow() {
  try {
    const [res] = await chrome.scripting.executeScript({
      target: { tabId: tab.id },
      func: () => performance.getEntriesByType('navigation')[0]?.responseStatus,
    });
    return res.result === 401;
  } catch {
    return true;
  }
}

function element(parent, tag, cls, text) {
  const el = document.createElement(tag);
  el.className = cls;
  el.textContent = text;
  parent.append(el);
  return el;
}

function button(parent, text, cls, action) {
  const b = element(parent, 'button', cls, text);
  b.type = 'button';
  b.addEventListener('click', () => run(action));
  return b;
}

function iconButton(parent, name, label, action) {
  const b = button(parent, '', 'icon', action);
  b.ariaLabel = b.title = label;
  const svg = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
  svg.append(document.createElementNS(svg.namespaceURI, 'use'));
  svg.firstChild.setAttribute('href', `#i-${name}`);
  b.append(svg);
}

// card — первая запись для открытого сайта, крупно.
function card(it) {
  const li = document.createElement('li');
  li.className = 'card';
  const head = element(li, 'div', 'head', '');
  const name = element(head, 'div', 'name', '');
  element(name, 'div', 'title', it.title);
  element(name, 'div', 'sub', [it.username, it.folder].filter(Boolean).join(' · '));
  iconButton(head, 'edit', t('action.edit'), () => openEditor({ id: it.id }));
  button(li, t('action.fill'), 'main', () => fill(it));
  const copies = element(li, 'div', 'row', '');
  button(copies, t('action.copy_password'), '', () => copyField(it, 'password'));
  button(copies, t('action.copy_username'), '', () => copyField(it, 'username'));
  return li;
}

function row(it) {
  const li = document.createElement('li');
  const name = element(li, 'div', 'name', '');
  element(name, 'span', 'title', it.title);
  element(name, 'span', 'sub', it.username);
  name.title = [it.title, it.username, it.url, it.folder].filter(Boolean).join('\n');
  if (it.match) button(li, t('action.fill'), '', () => fill(it));
  iconButton(li, 'username', t('action.copy_username'), () => copyField(it, 'username'));
  iconButton(li, 'password', t('action.copy_password'), () => copyField(it, 'password'));
  iconButton(li, 'edit', t('action.edit'), () => openEditor({ id: it.id }));
  return li;
}

async function copyField(it, field) {
  await copy(it.id, field);
  say(field === 'password' ? t('clipboard.password_copied') : t('clipboard.username_copied'));
}

async function fill(it) {
  const result = await fillTab(call, tab.id, tabUrl, it.id);
  const text = {
    both: t('fill.both'),
    password: t('fill.password_only'),
    username: t('fill.username_only'),
    moved: t('ext.page_changed'),
  }[result];
  say(text ?? t('fill.no_fields'), !text || result === 'moved');
}

$('unlock').addEventListener('submit', (ev) => {
  ev.preventDefault();
  const button = $('unlock').querySelector('button');
  const password = $('master').value;
  $('master').value = '';
  button.disabled = true;
  button.ariaBusy = 'true';
  say(t('unlock.checking'));
  run(async () => {
    await call({ op: 'unlock', password });
    show(true);
    await refresh();
    await drawAuto();
  }).finally(() => { button.disabled = false; button.ariaBusy = 'false'; });
});

$('settings').addEventListener('click', () => run(() => openSetup()));
$('about').addEventListener('click', () => run(openAbout));
$('import').addEventListener('click', () => run(() => openSetup('import')));
$('query').addEventListener('input', () => run(refresh));
$('query').addEventListener('keydown', (ev) => {
  if (ev.key !== 'Enter' || !items.length) return;
  ev.preventDefault();
  run(() => (items[0].match ? fill(items[0]) : copyField(items[0], 'password')));
});
const add = () => run(() => openEditor(site ? { url: site.origin, title: site.hostname } : {}));
$('add').addEventListener('click', add);
$('first').addEventListener('click', add);
$('lock').addEventListener('click', () => run(async () => {
  await call({ op: 'lock' });
  $('matches').replaceChildren();
  $('list').replaceChildren();
  $('query').value = '';
  show(false);
  say(t('vault.locked'));
}));

$('here-title').textContent = t('popup.for_site', site?.hostname ?? '');
$('first').textContent = site ? t('action.add_site', site.hostname) : t('action.create_entry');

run(async () => {
  if (!(await prepare())) return; // открылась страница настройки
  const { unlocked } = await call({ op: 'status' });
  show(unlocked);
  if (unlocked) {
    await refresh();
    await drawAuto();
  }
});
