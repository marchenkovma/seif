// Ключ и база живут в Web Worker внутри offscreen-документа расширения.
import { check } from './check.js';
import { lang } from './i18n.js';
import { openSetup } from './nav.js';
import { load } from './storage.js';

export { openEditor, openSetup } from './nav.js';

export const needsCopy = async () => Boolean(await load('dirty'));

export async function prepare() {
  if (await load('vault')) return true;
  await openSetup();
  return false;
}

export async function call(req) {
  const open = await chrome.runtime.getContexts({ contextTypes: ['OFFSCREEN_DOCUMENT'] });
  if (!open.length) {
    if (req.op === 'status' || req.op === 'lock') return { unlocked: false };
    await chrome.offscreen.createDocument({
      url: 'offscreen.html',
      reasons: ['WORKERS', 'CLIPBOARD'],
      justification: 'Decrypting the vault in the background and clearing the clipboard',
    });
  }
  return check(await chrome.runtime.sendMessage({ ...req, lang }));
}

export async function copy(entry, field) {
  const r = await call({ op: 'copy', entry, field });
  await navigator.clipboard.writeText(r.value);
}
