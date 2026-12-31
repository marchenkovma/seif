import { t } from './i18n.js';
import { call } from './backend.js';

const FIELDS = ['title', 'username', 'password', 'url', 'folder', 'notes'];
const $ = (id) => document.getElementById(id);
const params = new URLSearchParams(location.search);
const id = params.get('id') ?? '';
let updated; // время последней правки: ядро сверит его при сохранении
let dirty = false;
let busy = false;

function say(text, error = false) {
  $('status').textContent = text;
  $('status').classList.toggle('error', error);
}

async function run(action) {
  if (busy) return;
  busy = true;
  try {
    await action();
  } catch (e) {
    say(e.locked ? t('База закрыта. Откройте её через значок Сейфа и повторите: введённое здесь сохранится') : e.message, true);
  }
  busy = false;
}

function reveal(on) {
  $('password').type = on ? 'text' : 'password';
  $('show').textContent = on ? t('Скрыть') : t('Показать');
}

async function open() {
  const { data } = await call({ op: 'get', entry: id });
  for (const f of FIELDS) $(f).value = data[f];
  updated = data.updated;
  $('heading').textContent = t('Изменить запись');
  $('form').hidden = false;
  $('delete').hidden = false;
}

$('form').addEventListener('input', () => { dirty = true; disarm(); });
$('show').addEventListener('click', () => reveal($('password').type === 'password'));
$('generate').addEventListener('click', () => run(async () => {
  $('password').value = (await call({ op: 'generate' })).password;
  dirty = true;
  reveal(true);
  say(t('Новый пароль ещё не сохранён'));
}));

$('form').addEventListener('submit', (ev) => {
  ev.preventDefault();
  run(async () => {
    const data = { id, updated };
    for (const f of FIELDS) data[f] = $(f).value;
    await call({ op: 'save', data });
    dirty = false;
    await finish(t('Сохранено. Вкладку можно закрыть'));
  });
});

// Удаление — вторым нажатием на ту же кнопку.
let armed = false;
function disarm() {
  armed = false;
  $('delete').textContent = t('Удалить');
}
$('delete').addEventListener('click', () => {
  if (!armed) {
    armed = true;
    $('delete').textContent = t('Точно удалить?');
    return;
  }
  run(async () => {
    await call({ op: 'delete', entry: id });
    dirty = false;
    await finish(t('Удалено. Вкладку можно закрыть'));
  });
});

// finish прячет форму, чтобы запись нельзя было случайно сохранить второй раз.
async function finish(text) {
  $('form').replaceChildren();
  $('heading').textContent = text;
}

window.addEventListener('beforeunload', (ev) => { if (dirty) ev.preventDefault(); });

if (id) {
  $('form').hidden = true;
  run(open).then(() => {
    if ($('form').hidden) $('heading').textContent = t('Не удалось открыть запись. Откройте базу через значок Сейфа и нажмите «Изменить» ещё раз');
  });
} else {
  $('url').value = params.get('url') ?? '';
  $('title').value = params.get('title') ?? '';
  $('folder').value = params.get('folder') ?? '';
  $('title').focus();
}

// Подсказка существующих папок. Без неё форма работает, поэтому ошибка не важна.
call({ op: 'folders' }).then((r) => {
  $('folder-names').replaceChildren(...(r.folders ?? []).filter((f) => f.name).map((f) => new Option(f.name)));
}, () => {});
