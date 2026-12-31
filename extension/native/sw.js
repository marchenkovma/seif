// Держит соединение с seif.exe. Пока оно открыто, Chrome не выгружает worker.
import { t } from './i18n.js';

let port = null;
let nextId = 1;
const waiting = new Map();

function connect() {
  const p = chrome.runtime.connectNative('by.seif.host');
  p.onMessage.addListener((r) => {
    waiting.get(r.id)?.(r);
    waiting.delete(r.id);
  });
  p.onDisconnect.addListener(() => {
    const reason = chrome.runtime.lastError?.message ?? '';
    const error = /not found|forbidden/i.test(reason)
      ? t('Chrome не находит программу Сейф. Установите её, а если скачали архив, запустите из его папки install.cmd')
      : t('Соединение с программой Сейф закрыто. {0}', reason);
    if (port === p) port = null;
    for (const done of waiting.values()) done({ error, unlocked: false });
    waiting.clear();
  });
  return p;
}

chrome.runtime.onMessage.addListener((req, sender, reply) => {
  // Отвечаем только собственным страницам расширения.
  if (!sender.url?.startsWith(chrome.runtime.getURL(''))) return false;
  const id = nextId++;
  waiting.set(id, reply);
  port ??= connect();
  port.postMessage({ ...req, id });
  if (req.op === 'lock') {
    // После блокировки программа не нужна: закрываем её вместе с памятью.
    const p = port;
    waiting.set(id, (r) => { reply(r); p.disconnect(); if (port === p) port = null; });
  }
  return true;
});
