// Держит соединение с seif.exe. Пока оно открыто, Chrome не выгружает worker.
import { lang, t } from './i18n.js';
import { onLogin, startAuth } from './auth.js';
import { check } from './check.js';
import { fillTab } from './fill.js';
import { matches } from './site.js';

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

function send(req, reply) {
  const id = nextId++;
  waiting.set(id, reply);
  port ??= connect();
  port.postMessage({ ...req, id });
  return id;
}

const call = async (req) => check(await new Promise((done) => { send({ ...req, lang }, done); }));

startAuth(call);

// Сочетание клавиш заполняет форму, если всё ясно без вопросов: база открыта,
// подходит одна запись и на странице есть поля. Иначе открывается окно Сейфа.
chrome.commands.onCommand.addListener(async (command, tab) => {
  if (command !== 'fill') return;
  try {
    const found = await matches(call, tab.url);
    if (found.length === 1 && /both|password|username/.test(await fillTab(call, tab.id, tab.url, found[0].id))) return;
  } catch {
    // Причину покажет окно.
  }
  await chrome.action.openPopup().catch(() => {});
});

chrome.runtime.onMessage.addListener((req, sender, reply) => {
  // Отвечаем только собственным страницам расширения.
  if (!sender.url?.startsWith(chrome.runtime.getURL(''))) return false;
  if (req.login) {
    reply(onLogin(req));
    return false;
  }
  const id = send(req, reply);
  if (req.op === 'lock') {
    // После блокировки программа не нужна: закрываем её вместе с памятью.
    const p = port;
    waiting.set(id, (r) => { reply(r); p.disconnect(); if (port === p) port = null; });
  }
  return true;
});
