// Ключ и база живут в seif.exe. Service worker только передаёт сообщения.
import { check } from './check.js';
import { lang } from './i18n.js';
import { openSetup } from './nav.js';

export { openEditor, openSetup } from './nav.js';

export const call = async (req) => check(await chrome.runtime.sendMessage({ ...req, lang }));
export const needsCopy = async () => false; // база и так в файле

export async function prepare() {
  if (!(await call({ op: 'status' })).noVault) return true;
  await openSetup();
  return false;
}

// Пароль в буфер кладёт сам seif.exe: в журнал Win+V он не попадает.
export const copy = (entry, field) => call({ op: 'copy', entry, field });
