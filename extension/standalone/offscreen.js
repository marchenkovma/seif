import { t } from './i18n.js';
import { load, saveVault } from './storage.js';

const LOCK_AFTER = 5 * 60_000;
const CLIP_FOR = 20_000;

const worker = new Worker('worker.js');
const waiting = [];
worker.onmessage = (ev) => waiting.shift()(ev.data);
worker.onerror = () => waiting.splice(0).forEach((done) => done({ error: t('Ядро не запустилось'), unlocked: false }));
const ask = (req, bytes = null) => new Promise((done) => {
  waiting.push(done);
  worker.postMessage({ req, file: bytes }, bytes ? [bytes.buffer] : []);
});

let copied = '';
let clipTimer = 0;
let used = Date.now();

// clearClipboard стирает буфер, только если в нём всё ещё наш текст.
function clearClipboard() {
  clearTimeout(clipTimer);
  if (!copied) return;
  const box = document.getElementById('buffer');
  box.value = '';
  box.focus();
  document.execCommand('paste');
  if (box.value === copied) {
    box.value = ' '; // пустую строку скопировать нельзя
    box.select();
    document.execCommand('copy');
  }
  box.value = copied = '';
}

// lock закрывает документ: вместе с Worker пропадает вся его память с ключом.
function lock() {
  clearClipboard();
  worker.terminate();
  window.close();
}

// store сохраняет изменение на диск и только потом принимает его в ядре.
async function store(r) {
  const bytes = Uint8Array.from(atob(r.file), (c) => c.charCodeAt(0));
  delete r.file;
  try {
    await saveVault(bytes, true);
  } catch (e) {
    const { unlocked } = await ask({ op: 'rollback' });
    return { error: t('Не сохранено: {0}', e.message), unlocked };
  }
  const done = await ask({ op: 'commit' });
  return done.error ? done : { ...r, unlocked: true };
}

async function handle(req) {
  if (Date.now() - used >= LOCK_AFTER || req.op === 'lock') {
    setTimeout(lock); // сначала уйдёт ответ
    return req.op === 'lock' ? { unlocked: false } : { error: t('База закрыта'), unlocked: false };
  }
  if (req.op !== 'status') used = Date.now();
  const r = await ask(req, req.op === 'unlock' ? await load('vault') : null);
  if (r.file) return store(r);
  if (req.op === 'copy' && r.value) {
    copied = r.value;
    clearTimeout(clipTimer);
    clipTimer = setTimeout(clearClipboard, CLIP_FOR);
  }
  return r;
}

// Запросы идут строго по одному: между записью на диск и commit ничего не вклинится.
let queue = Promise.resolve();
const enqueue = (action) => {
  const result = queue.then(action);
  queue = result.catch(() => {});
  return result;
};

chrome.runtime.onMessage.addListener((req, sender, reply) => {
  if (!sender.url?.startsWith(chrome.runtime.getURL(''))) return false;
  enqueue(() => handle(req)).then(reply, (e) => reply({ error: e.message }));
  return true;
});

// Проверка по часам, а не один таймер: так учитывается и сон компьютера.
setInterval(() => enqueue(() => { if (Date.now() - used >= LOCK_AFTER) lock(); }), 5000);
