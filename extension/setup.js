import { t } from './i18n.js';
import { call } from './backend.js';
import * as own from './own.js';

const MIN_MASTER = 12; // как vault.MinMasterLen
const MAX_CSV = 5 * 1024 * 1024;
const $ = (id) => document.getElementById(id);

function say(id, text, error = false) {
  $(id).textContent = text;
  $(id).classList.toggle('error', error);
}

// on выполняет действие по событию, не давая запустить его дважды.
function on(id, event, statusId, action) {
  let busy = false;
  $(id).addEventListener(event, async (ev) => {
    ev.preventDefault();
    if (busy) return;
    busy = true;
    try {
      await action();
    } catch (e) {
      if (e.name !== 'AbortError') say(statusId, e.message, true);
    }
    busy = false;
  });
}

const refresh = () => own.refresh().catch((e) => say('status', e.message, true));
own.init();

on('create', 'submit', 'create-status', async () => {
  const password = $('pw1').value;
  if ([...password].length < MIN_MASTER) throw new Error(t('master.too_short', MIN_MASTER));
  if (password !== $('pw2').value) throw new Error(t('master.mismatch'));
  say('create-status', t('vault.creating'));
  await call({ op: 'create', password });
  $('create').reset();
  say('create-status', t('setup.created'));
  await refresh();
});

on('import', 'submit', 'import-status', async () => {
  const f = $('csv').files[0];
  if (f.size > MAX_CSV) throw new Error(t('import.too_large'));
  const csv = await new Promise((resolve, reject) => {
    const r = new FileReader();
    r.onload = () => resolve(r.result.slice(r.result.indexOf(',') + 1)); // base64 из data:
    r.onerror = () => reject(r.error);
    r.readAsDataURL(f);
  });
  $('warnings').replaceChildren();
  let r;
  try {
    r = await call({ op: 'import', csv });
  } catch (e) {
    throw e.locked ? new Error(t('import.vault_locked')) : e;
  }
  $('import').reset();
  say('import-status', t('import.added_delete_csv', r.added ?? 0, r.dup ?? 0));
  $('warnings').replaceChildren(...(r.warnings ?? []).map((w) => {
    const li = document.createElement('li');
    li.textContent = w;
    return li;
  }));
  await refresh();
});

// Раздел из адреса показываем, когда лишние уже скрыты.
refresh().then(() => $(location.hash.slice(1))?.scrollIntoView());
