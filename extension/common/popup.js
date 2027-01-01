import { t } from './i18n.js';
import { call, copy, needsCopy, openEditor, openSetup, prepare } from './backend.js';
import { fillTab } from './fill.js';
import { pattern } from './site.js';

const $ = (id) => document.getElementById(id);
const [tab] = await chrome.tabs.query({ active: true, currentWindow: true });
const tabUrl = tab?.url ?? '';
let items = [];
let folder = null; // выбранная папка; null — все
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
  const r = await call({ op: 'list', query: $('query').value, folder: folder ?? undefined, tabUrl });
  $('copy').hidden = !(await needsCopy());
  if (n !== lastList) return; // уже пришёл ответ на более новый запрос
  if (!drawFolders(r.folders ?? [])) return refresh();
  items = r.items ?? [];
  $('list').replaceChildren(...items.map(row));
  const total = r.total ?? 0;
  if (!total) say($('query').value || folder !== null ? t('list.no_match') : t('popup.empty'));
  else say(total > items.length ? t('list.shown_of', items.length, total) : t('list.count', total));
}

// drawFolders обновляет выбор папки. Возвращает false, если выбранной папки
// больше нет: выбор сброшен, список нужно запросить заново.
function drawFolders(list) {
  const named = list.some((f) => f.name);
  const all = list.reduce((sum, f) => sum + f.count, 0);
  $('folders').replaceChildren(
    new Option(t('folder.all', all), '*'),
    ...list.map((f) => new Option(`${f.name || t('folder.none')} (${f.count})`, `=${f.name}`)),
  );
  $('folders').hidden = !named;
  const found = folder === null || (named && list.some((f) => f.name === folder));
  if (!found) folder = null;
  $('folders').value = folder === null ? '*' : `=${folder}`;
  return found;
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

function row(it) {
  const li = document.createElement('li');
  const add = (parent, tag, cls, text) => {
    const el = document.createElement(tag);
    el.className = cls;
    el.textContent = text;
    parent.append(el);
    return el;
  };
  add(li, 'div', 'title', it.title);
  add(li, 'div', 'sub', [it.username, it.url, it.folder].filter(Boolean).join(' · '));
  const actions = add(li, 'div', 'actions', '');
  const button = (text, cls, action, title = text) => {
    const b = add(actions, 'button', cls, text);
    b.type = 'button';
    b.title = title;
    b.addEventListener('click', () => run(action));
  };
  if (it.match) button(t('action.fill'), 'main', () => fill(it));
  button(t('field.password'), '', () => copyField(it, 'password'), t('action.copy_password'));
  button(t('field.username'), '', () => copyField(it, 'username'), t('action.copy_username'));
  button(t('action.edit'), '', () => openEditor({ id: it.id }));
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

$('folders').addEventListener('change', () => {
  folder = $('folders').value === '*' ? null : $('folders').value.slice(1);
  run(refresh);
});
$('about').addEventListener('click', () => run(() => openSetup('about')));
$('query').addEventListener('input', () => run(refresh));
$('query').addEventListener('keydown', (ev) => {
  if (ev.key !== 'Enter' || !items.length) return;
  ev.preventDefault();
  run(() => (items[0].match ? fill(items[0]) : copyField(items[0], 'password')));
});
$('copy').querySelector('button').addEventListener('click', () => run(() => openSetup()));
$('add').addEventListener('click', () => run(() => openEditor(
  /^https?:/.test(tabUrl) ? { url: new URL(tabUrl).origin, title: new URL(tabUrl).hostname, folder: folder ?? '' } : { folder: folder ?? '' },
)));
$('lock').addEventListener('click', () => run(async () => {
  await call({ op: 'lock' });
  $('list').replaceChildren();
  $('query').value = '';
  folder = null;
  show(false);
  say(t('vault.locked'));
}));

run(async () => {
  if (!(await prepare())) return; // открылась страница настройки
  const { unlocked } = await call({ op: 'status' });
  show(unlocked);
  if (unlocked) {
    await refresh();
    await drawAuto();
  }
});
