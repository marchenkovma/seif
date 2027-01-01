import { t } from './i18n.js';

// check превращает ответ ядра с ошибкой в исключение.
export function check(r) {
  if (!r) throw new Error(t('ext.no_reply'));
  if (r.error) throw Object.assign(new Error(r.error), { locked: r.unlocked === false });
  return r;
}
