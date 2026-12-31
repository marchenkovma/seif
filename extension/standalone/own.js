// Часть страницы настройки, своя у автономного варианта: база внутри
// расширения, копия в файл и загрузка из файла.
import { t } from './i18n.js';
import { call } from './backend.js';
import { load, markSaved, saveVault } from './storage.js';

const $ = (id) => document.getElementById(id);
let confirmed = '';

export async function refresh() {
  const vault = await load('vault');
  const dirty = await load('dirty');
  confirmed = '';
  $('copy').hidden = !vault;
  $('backup').hidden = !(await load('backup'));
  if (!vault) {
    const old = await load('file'); // версия 0.5 работала с самим файлом
    $('current').textContent = old
      ? t('Теперь база хранится внутри расширения. Загрузите ниже свой файл {0}.', old.name)
      : t('Базы ещё нет. Загрузите готовую или создайте новую.');
    return;
  }
  $('current').textContent = [
    t('База хранится внутри расширения, зашифрованная.'),
    dirty ? t('После последней копии были изменения.') : t('Копия в файле актуальна.'),
    t('Если удалить расширение или профиль Chrome, останется только копия.'),
  ].join(' ');
}

// confirmReplace не даёт потерять текущую базу: без свежей копии заменить
// её нельзя, а с копией нужно нажать кнопку второй раз.
async function confirmReplace(form) {
  if (!(await load('vault'))) return;
  if (await load('dirty')) throw new Error(t('Сначала сохраните копию текущей базы: в ней есть изменения'));
  if (confirmed === form) return;
  confirmed = form;
  throw new Error(t('Текущая база будет заменена. Нажмите ещё раз, чтобы подтвердить'));
}

async function saveFile(name, bytes) {
  const h = await window.showSaveFilePicker({ suggestedName: name });
  const w = await h.createWritable();
  await w.write(bytes);
  await w.close();
  if ((await h.getFile()).size !== bytes.length) throw new Error(t('Копия записалась не полностью'));
  return h.name;
}

export const beforeCreate = () => confirmReplace('create');

export function init({ on, say }) {
  $('load-section').hidden = false;

  on('copy', 'click', 'status', async () => {
    const bytes = await load('vault');
    const name = await saveFile('notes.dat', bytes);
    // Пока было открыто окно сохранения, база могла измениться.
    const now = await load('vault');
    if (now.length === bytes.length && now.every((x, i) => x === bytes[i])) await markSaved();
    say('status', t('Копия сохранена: {0}', name));
    await refresh();
  });

  on('backup', 'click', 'status', async () => {
    const { name, bytes } = await load('backup');
    say('status', t('Предыдущая версия сохранена: {0}', await saveFile(`${name}.bak`, bytes)));
  });

  on('load', 'submit', 'load-status', async () => {
    const bytes = new Uint8Array(await $('file').files[0].arrayBuffer());
    if (new TextDecoder().decode(bytes.slice(0, 4)) !== 'SEIF') throw new Error(t('Это не файл базы Сейфа'));
    await confirmReplace('load');
    await call({ op: 'lock' }); // в памяти может быть открыта прежняя база
    await saveVault(bytes, false);
    confirmed = '';
    $('load').reset();
    say('load-status', t('База загружена. Нажмите значок Сейфа и введите её мастер-пароль.'));
    await refresh();
  });
}
