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
  if (!total) say($('query').value || folder !== null ? t('Ничего не найдено') : t('База пустая. Нажмите «Добавить»'));
  else say(total > items.length ? t('Показано {0} из {1}, уточните поиск', items.length, total) : t('Записей: {0}', total));
}

// drawFolders обновляет выбор папки. Возвращает false, если выбранной папки
// больше нет: выбор сброшен, список нужно запросить заново.
function drawFolders(list) {
  const named = list.some((f) => f.name);
  const all = list.reduce((sum, f) => sum + f.count, 0);
  $('folders').replaceChildren(
    new Option(t('Все папки ({0})', all), '*'),
    ...list.map((f) => new Option(`${f.name || t('Без папки')} (${f.count})`, `=${f.name}`)),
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
    ? t('Автоматический вход на этот сайт включён.')
    : t('Сайт спрашивает пароль в окошке браузера. Сейф может отвечать сам.');
  const button = $('auto').querySelector('button');
  button.textContent = on ? t('Выключить') : t('Входить автоматически');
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
  if (it.match) button(t('Заполнить'), 'main', () => fill(it));
  button(t('Пароль'), '', () => copyField(it, 'password'), t('Копировать пароль'));
  button(t('Логин'), '', () => copyField(it, 'username'), t('Копировать логин'));
  button(t('Изменить'), '', () => openEditor({ id: it.id }));
  return li;
}

async function copyField(it, field) {
  await copy(it.id, field);
  say(field === 'password' ? t('Пароль скопирован, буфер очистится через 20 с') : t('Логин скопирован, буфер очистится через 20 с'));
}

async function fill(it) {
  const result = await fillTab(call, tab.id, tabUrl, it.id);
  const text = {
    both: t('Логин и пароль заполнены'),
    password: t('Пароль заполнен'),
    username: t('Заполнен логин. На следующем шаге нажмите «Заполнить» ещё раз'),
    moved: t('Страница сменилась, откройте окно ещё раз'),
  }[result];
  say(text ?? t('На странице не нашлось полей входа'), !text || result === 'moved');
}

$('unlock').addEventListener('submit', (ev) => {
  ev.preventDefault();
  const button = $('unlock').querySelector('button');
  const password = $('master').value;
  $('master').value = '';
  button.disabled = true;
  button.ariaBusy = 'true';
  say(t('Проверяю пароль…'));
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
  say(t('База закрыта'));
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
