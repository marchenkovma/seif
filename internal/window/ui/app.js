'use strict';
// Запрос к программе: seifCall создаёт Go, ответ приходит в seifAnswer.
const waiting = new Map();
// После смены языка страница новая: старые ответы не должны совпасть с её запросами.
let calls = Date.now();
const key = document.querySelector('meta[name=seif-key]').content;
window.seifAnswer = (id, r) => { waiting.get(id)?.(r); waiting.delete(id); };
async function call(req) {
  const id = ++calls;
  const r = await new Promise((done) => { waiting.set(id, done); window.seifCall(key, { ...req, id }); });
  if (r.error) throw Object.assign(new Error(r.error), { locked: !r.unlocked });
  return r;
}

localize(document.documentElement.lang, JSON.parse(document.getElementById('words').textContent));

const FIELDS = ['title', 'username', 'password', 'url', 'folder', 'notes'];
const MIN_MASTER = 12; // как vault.MinMasterLen
const MAX_CSV = 5 * 1024 * 1024;
const $ = (id) => document.getElementById(id);

let creating = false; // базы ещё нет
let items = [];
let folder = null; // выбранная папка; null — все
let current = null; // открытая запись; id пустой у новой
let editing = false; // запись открыта для изменения
let empty = false; // в базе нет ни одной записи
let dirty = false;
let discard = false; // предупреждение о несохранённом уже показано
let armed = false; // «Удалить» нажато один раз
let lists = 0;

// icon меняет значок и подпись кнопки.
function icon(button, name, label) {
  button.querySelector('use').setAttribute('href', `#i-${name}`);
  button.ariaLabel = button.title = label;
}

function say(text, error = false, id = 'status') {
  $(id).textContent = text;
  $(id).classList.toggle('error', error);
}

// run выполняет одно действие за раз: второй щелчок ничего не делает.
let busy = false;
async function run(action, statusId = 'status') {
  if (busy) return;
  busy = true;
  try {
    await action();
  } catch (e) {
    if (e.locked && !$('vault').hidden) await showLock(e.message);
    else say(e.message, true, statusId);
  } finally {
    busy = false;
  }
}

// ---------- блокировка ----------

function revealMaster(on) {
  $('pw1').type = $('pw2').type = on ? 'text' : 'password';
  $('show-master').textContent = on ? t('action.hide') : t('action.show');
}
$('show-master').addEventListener('click', () => revealMaster($('pw1').type === 'password'));

async function showLock(message = '') {
  // Ничего из базы не должно остаться на странице.
  closeForm();
  items = [];
  $('list').replaceChildren();
  $('count').textContent = '';
  $('query').value = '';
  folder = null;
  empty = false;
  drawFolders([]);
  $('import-form').reset();
  $('warnings').replaceChildren();
  for (const d of document.querySelectorAll('dialog[open]')) d.close();
  say('');
  $('unlock').reset();
  revealMaster(false);
  $('vault').hidden = true;
  $('lock').hidden = false;
  const r = await call({ op: 'status' });
  creating = Boolean(r.noVault);
  $('path').textContent = creating ? t('vault.new_path', r.path) : r.path;
  $('again').hidden = !creating;
  $('open').textContent = creating ? t('action.create_vault') : t('action.open');
  say(message, false, 'lock-status');
  $('pw1').focus();
}

async function showVault() {
  $('lock').hidden = true;
  $('vault').hidden = false;
  await refresh();
  $(empty ? 'first' : 'query').focus();
}

$('unlock').addEventListener('submit', (ev) => {
  ev.preventDefault();
  run(async () => {
    const password = $('pw1').value;
    if (creating) {
      if ([...password].length < MIN_MASTER) throw new Error(t('master.too_short', MIN_MASTER));
      if (password !== $('pw2').value) throw new Error(t('master.mismatch'));
    }
    say(creating ? t('vault.creating') : t('unlock.checking'), false, 'lock-status');
    $('open').disabled = true;
    $('open').ariaBusy = 'true';
    try {
      await call({ op: creating ? 'create' : 'unlock', password });
    } finally {
      $('open').disabled = false;
      $('open').ariaBusy = 'false';
      if (!creating) $('pw1').value = '';
    }
    $('unlock').reset();
    revealMaster(false);
    await showVault();
  }, 'lock-status');
});

$('close').addEventListener('click', () => run(async () => {
  if (!mayLeave()) return;
  await call({ op: 'lock' });
  await showLock(t('vault.locked'));
}));

// ---------- список ----------

async function refresh() {
  const n = ++lists;
  const r = await call({ op: 'list', query: $('query').value, folder: folder ?? undefined });
  if (n !== lists) return; // уже пришёл ответ на более новый запрос
  if (!drawFolders(r.folders ?? [])) return refresh();
  items = r.items ?? [];
  $('list').replaceChildren(...items.map((it) => {
    const li = document.createElement('li');
    const b = document.createElement('button');
    b.type = 'button';
    b.dataset.id = it.id;
    for (const [cls, text] of [['title', it.title], ['sub', [it.username, it.folder].filter(Boolean).join(' · ')]]) {
      const div = document.createElement('div');
      div.className = cls;
      div.textContent = text;
      b.append(div);
    }
    b.addEventListener('click', () => run(() => select(it.id)));
    li.append(b);
    return li;
  }));
  empty = !(r.folders ?? []).length;
  arrange();
  mark();
  const total = r.total ?? 0;
  $('count').textContent = !total
    ? ($('query').value || folder !== null ? t('list.no_match') : '')
    : total > items.length ? t('list.shown_of', items.length, total) : t('list.count', total);
}

// arrange выбирает, что показать справа: приглашение в пустой базе,
// запись, её изменение или подсказку.
function arrange() {
  const welcome = empty && !current;
  $('welcome').hidden = !welcome;
  $('side').hidden = $('detail').hidden = welcome;
  $('view').hidden = !current || editing;
  $('form').hidden = !editing;
  $('empty').hidden = Boolean(current);
}

// drawFolders обновляет колонку папок. Возвращает false, если выбранной папки
// больше нет: выбор сброшен, список нужно запросить заново.
function drawFolders(list) {
  const named = list.filter((f) => f.name);
  const all = list.reduce((sum, f) => sum + f.count, 0);
  const found = folder === null || (named.length > 0 && list.some((f) => f.name === folder));
  if (!found) folder = null;
  const focused = $('folders').contains(document.activeElement);
  const button = (name, text, count) => {
    const b = document.createElement('button');
    b.type = 'button';
    b.setAttribute('aria-current', name === folder);
    for (const part of [text, count]) {
      const span = document.createElement('span');
      span.textContent = part;
      b.append(span);
    }
    b.addEventListener('click', () => {
      folder = name;
      refresh().catch(failed);
    });
    return b;
  };
  const title = document.createElement('p');
  title.textContent = t('folder.title');
  $('folders').replaceChildren(button(null, t('folder.everything'), all), title,
    ...list.map((f) => button(f.name, f.name || t('folder.none'), f.count)));
  $('folder-names').replaceChildren(...named.map((f) => new Option(f.name)));
  $('folders').hidden = !named.length;
  if (focused) $('folders').querySelector('[aria-current=true]').focus();
  return found;
}

const failed = (e) => (e.locked ? showLock(e.message) : say(e.message, true));

function mark() {
  for (const b of $('list').querySelectorAll('button')) {
    const on = Boolean(current?.id) && b.dataset.id === current.id;
    b.setAttribute('aria-current', on);
    if (on) b.scrollIntoView({ block: 'nearest' });
  }
}

$('query').addEventListener('input', () => {
  refresh().catch(failed);
});
$('query').addEventListener('keydown', (ev) => {
  const step = { ArrowDown: 1, ArrowUp: -1 }[ev.key];
  if (step && items.length) {
    ev.preventDefault();
    const i = items.findIndex((it) => it.id === current?.id);
    const next = items[Math.max(0, Math.min(items.length - 1, i + step))];
    if (next.id !== current?.id) run(() => select(next.id));
  } else if (ev.key === 'Enter' && items.length) {
    const it = items.find((x) => x.id === current?.id) ?? items[0];
    run(() => copy(it.id, 'password'));
  }
});

// ---------- запись ----------

// mayLeave: первый раз предупреждает о несохранённом, второй раз отпускает.
function mayLeave() {
  if (!dirty || discard) return true;
  discard = true;
  say(t('editor.unsaved'), true);
  return false;
}

function setDirty(on) {
  dirty = on;
  discard = false;
  $('save').disabled = !on;
  armed = false;
  $('delete').textContent = t('action.delete_entry');
}

function reveal(on) {
  $('password').type = on ? 'text' : 'password';
  icon($('show'), on ? 'hide' : 'eye', on ? t('action.hide') : t('action.show'));
}

// peek показывает пароль открытой записи.
let peeking = false;
function peek(on) {
  peeking = on;
  const password = current?.password ?? '';
  $('view-password').textContent = !password ? '—' : on ? password : '•'.repeat(12);
  $('view-password').classList.toggle('code', on);
  icon($('peek'), on ? 'hide' : 'eye', on ? t('action.hide') : t('action.show'));
}

function closeForm() {
  current = null;
  editing = false;
  $('form').reset();
  for (const id of ['heading', 'meta', 'view-username', 'view-url', 'view-notes', 'form-title']) $(id).textContent = '';
  reveal(false);
  peek(false);
  setDirty(false);
  arrange();
  mark();
}

// openView показывает запись. Изменить её можно только по кнопке.
function openView(entry) {
  closeForm();
  current = entry;
  $('heading').textContent = entry.title;
  const day = new Date(entry.updated ?? 0);
  const changed = day.getFullYear() > 1970 ? t('entry.updated', day.toLocaleDateString(document.documentElement.lang)) : '';
  $('meta').textContent = [entry.folder, changed].filter(Boolean).join(' · ');
  $('view-username').textContent = entry.username || '—';
  $('copy-username').hidden = !entry.username;
  $('copy-password').hidden = $('peek').hidden = !entry.password;
  $('view-url').textContent = entry.url || '—';
  // Что именно можно открыть, решает программа, здесь только вид кнопки.
  $('visit').hidden = !entry.url || (/^[a-z][a-z0-9+.-]*:\/\//i.test(entry.url) && !/^https?:/i.test(entry.url));
  $('view-notes').textContent = entry.notes ?? '';
  $('view-notes-box').hidden = !entry.notes;
  peek(false);
  arrange();
  mark();
}

function openForm(entry) {
  closeForm();
  current = entry;
  editing = true;
  for (const f of FIELDS) $(f).value = entry[f] ?? '';
  $('form-title').textContent = entry.id ? t('editor.edit_title') : t('editor.new_title');
  $('delete').hidden = !entry.id;
  arrange();
  mark();
}

const get = async (id) => (await call({ op: 'get', entry: id })).data;

async function select(id) {
  if (!mayLeave()) return;
  openView(await get(id));
  say('');
}

async function copy(id, field) {
  await call({ op: 'copy', entry: id, field });
  say(field === 'password' ? t('clipboard.password_copied') : t('clipboard.username_copied'));
}

const create = () => run(async () => {
  if (!mayLeave()) return;
  openForm({ id: '', folder: folder ?? '' });
  say('');
  $('title').focus();
});
$('new').addEventListener('click', create);
$('first').addEventListener('click', create);
$('edit').addEventListener('click', () => run(async () => {
  openForm(await get(current.id)); // запись могли изменить из браузера
  say('');
  $('title').focus();
}));
$('cancel').addEventListener('click', () => run(async () => {
  if (!mayLeave()) return;
  if (current.id) openView(await get(current.id));
  else closeForm();
  say('');
}));
$('copy-password').addEventListener('click', () => run(() => copy(current.id, 'password')));
$('copy-username').addEventListener('click', () => run(() => copy(current.id, 'username')));
$('peek').addEventListener('click', () => peek(!peeking));
$('visit').addEventListener('click', () => run(() => ask(window.seifOpen(key, current.id))));
$('show').addEventListener('click', () => reveal($('password').type === 'password'));
$('form').addEventListener('input', () => setDirty(true));
$('generate').addEventListener('click', () => run(async () => {
  $('password').value = (await call({ op: 'generate' })).password;
  setDirty(true);
  reveal(true);
  say(t('editor.generated_unsaved'));
}));

$('form').addEventListener('submit', (ev) => {
  ev.preventDefault();
  if (!dirty) return;
  run(async () => {
    const data = { id: current.id, updated: current.updated };
    for (const f of FIELDS) data[f] = $(f).value;
    const r = await call({ op: 'save', data });
    setDirty(false);
    await refresh();
    openView(await get(r.entry));
    $('edit').focus();
    say(t('editor.saved'));
  });
});

$('delete').addEventListener('click', () => run(async () => {
  if (!armed) {
    armed = true;
    $('delete').textContent = t('action.delete_confirm');
    return;
  }
  const { title } = current;
  await call({ op: 'delete', entry: current.id });
  closeForm();
  await refresh();
  say(t('entry.deleted', title));
}));

// ---------- импорт ----------

const openImport = () => {
  if ($('settings').open) $('settings').close();
  $('import-form').reset();
  $('warnings').replaceChildren();
  say('', false, 'import-status');
  $('import-dialog').showModal();
};
for (const b of document.querySelectorAll('button.import')) b.addEventListener('click', openImport);
$('import-close').addEventListener('click', () => $('import-dialog').close());
$('import-form').addEventListener('submit', (ev) => {
  ev.preventDefault();
  run(async () => {
    const f = $('csv').files[0];
    if (!f) throw new Error(t('import.choose_csv'));
    if (f.size > MAX_CSV) throw new Error(t('import.too_large'));
    const csv = await new Promise((resolve, reject) => {
      const r = new FileReader();
      r.onload = () => resolve(r.result.slice(r.result.indexOf(',') + 1)); // base64 из data:
      r.onerror = () => reject(r.error);
      r.readAsDataURL(f);
    });
    const r = await call({ op: 'import', csv });
    $('import-form').reset();
    say(t('import.added_delete_csv', r.added ?? 0, r.dup ?? 0), false, 'import-status');
    $('warnings').replaceChildren(...(r.warnings ?? []).map((w) => {
      const li = document.createElement('li');
      li.textContent = w;
      return li;
    }));
    await refresh();
  }, 'import-status');
});

// ---------- настройки ----------

// ask переводит отказ программы в обычную ошибку: оболочки передают её по-разному.
const ask = (promise) => Promise.resolve(promise).catch((e) => { throw new Error(e?.message ?? e); });

$('open-settings').addEventListener('click', () => {
  say('', false, 'chrome-status');
  $('settings').showModal();
});
for (const b of document.querySelectorAll('button.about')) b.addEventListener('click', () => $('about').showModal());
$('connect').addEventListener('click', () => run(async () => {
  say(t('chrome.connected', await ask(window.seifChrome(key))), false, 'chrome-status');
}, 'chrome-status'));
// Адрес задан в программе: страница может попросить открыть только его.
$('site').addEventListener('click', () => window.seifSite(key));

// Программа запоминает язык и загружает страницу заново уже на нём.
for (const s of document.querySelectorAll('.lang')) {
  s.addEventListener('change', () => {
    const lang = s.value;
    s.value = document.documentElement.lang; // новый язык покажет новая страница
    $('settings').close();
    run(async () => {
      if (!mayLeave()) return;
      await ask(window.seifLang(key, lang));
    }, $('vault').hidden ? 'lock-status' : 'status');
  });
}

// ---------- фон ----------

// Файл, брошенный мимо поля выбора, окно открыло бы вместо Сейфа.
for (const type of ['dragover', 'drop']) {
  addEventListener(type, (ev) => { if (ev.target.type !== 'file') ev.preventDefault(); });
}


// Набор текста и щелчки откладывают автоблокировку.
let touched = 0;
for (const type of ['keydown', 'pointerdown']) {
  addEventListener(type, () => {
    if ($('vault').hidden || Date.now() - touched < 15000) return;
    touched = Date.now();
    call({ op: 'touch' }).catch(() => {});
  }, true);
}

// Базу мог закрыть таймер программы.
setInterval(async () => {
  if ($('vault').hidden || busy) return;
  const r = await call({ op: 'status' });
  if (!r.unlocked && !$('vault').hidden && !busy) await showLock(t('vault.locked_idle'));
}, 2000);

// Вернулись в окно: показать то, что за это время добавили из браузера.
addEventListener('focus', () => {
  if (!$('vault').hidden) run(refresh);
});

// После смены языка база может быть уже открыта.
async function start() {
  if ((await call({ op: 'status' })).unlocked) await showVault();
  else await showLock();
}
start().catch((e) => say(e.message, true, 'lock-status'));
