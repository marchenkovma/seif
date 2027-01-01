// Часть страницы настройки, своя у варианта с seif.exe: база в файле
// рядом с программой, создать новую можно, только если файла ещё нет.
import { t } from './i18n.js';
import { call } from './backend.js';

const $ = (id) => document.getElementById(id);

// Сочетание клавиш и сайты, на которых Сейф отвечает на окошко браузера.
async function drawQuick() {
  const [fill] = (await chrome.commands.getAll()).filter((c) => c.name === 'fill');
  $('shortcut').textContent = fill?.shortcut
    ? t('quick.shortcut', fill.shortcut)
    : t('quick.no_shortcut');
  const fixed = chrome.runtime.getManifest().host_permissions; // не настоящий сайт, см. auth.js
  const origins = ((await chrome.permissions.getAll()).origins ?? []).filter((o) => !fixed.includes(o));
  $('sites-note').textContent = origins.length
    ? t('quick.sites')
    : t('quick.how_to');
  $('sites').replaceChildren(...origins.map((origin) => {
    const li = document.createElement('li');
    li.className = 'row';
    const name = document.createElement('span');
    name.textContent = origin.replace(/\/\*$/, '');
    const off = document.createElement('button');
    off.type = 'button';
    off.textContent = t('quick.disable');
    off.addEventListener('click', () => chrome.permissions.remove({ origins: [origin] }));
    li.append(name, off);
    return li;
  }));
  $('quick').hidden = false;
}

export function init() {
  drawQuick();
  chrome.permissions.onAdded.addListener(drawQuick);
  chrome.permissions.onRemoved.addListener(drawQuick);
}
export async function beforeCreate() {}

export async function refresh() {
  const r = await call({ op: 'status' });
  $('current').textContent = r.noVault
    ? t('setup.no_vault_path', r.path)
    : t('setup.vault_path', r.path);
  $('create-section').hidden = !r.noVault && !$('create-status').textContent;
}
