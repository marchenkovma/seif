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
      ? t('setup.moved_inside', old.name)
      : t('setup.no_vault_load');
    return;
  }
  $('current').textContent = [
    t('setup.stored_in_extension'),
    dirty ? t('copy.changed_since') : t('copy.up_to_date'),
    t('setup.copy_only_left'),
  ].join(' ');
}

// confirmReplace не даёт потерять текущую базу: без свежей копии заменить
// её нельзя, а с копией нужно нажать кнопку второй раз.
async function confirmReplace(form) {
  if (!(await load('vault'))) return;
  if (await load('dirty')) throw new Error(t('copy.save_first'));
  if (confirmed === form) return;
  confirmed = form;
  throw new Error(t('setup.replace_confirm'));
}

async function saveFile(name, bytes) {
  const h = await window.showSaveFilePicker({ suggestedName: name });
  const w = await h.createWritable();
  await w.write(bytes);
  await w.close();
  if ((await h.getFile()).size !== bytes.length) throw new Error(t('copy.incomplete'));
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
    say('status', t('copy.saved', name));
    await refresh();
  });

  on('backup', 'click', 'status', async () => {
    const { name, bytes } = await load('backup');
    say('status', t('copy.previous_saved', await saveFile(`${name}.bak`, bytes)));
  });

  on('load', 'submit', 'load-status', async () => {
    const bytes = new Uint8Array(await $('file').files[0].arrayBuffer());
    if (new TextDecoder().decode(bytes.slice(0, 4)) !== 'SEIF') throw new Error(t('vault.error.not_vault'));
    await confirmReplace('load');
    await call({ op: 'lock' }); // в памяти может быть открыта прежняя база
    await saveVault(bytes, false);
    confirmed = '';
    $('load').reset();
    say('load-status', t('setup.loaded'));
    await refresh();
  });
}
