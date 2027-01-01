// Вход через окошко браузера (HTTP Basic и Digest, например из .htaccess).
//
// Chrome сообщает о таком запросе только для сайтов, доступ к которым
// пользователь выдал кнопкой «Входить автоматически». Доступ выдаётся на
// адрес вместе с протоколом и портом, поэтому пароль сайта с https://
// не уйдёт на http://.
//
// Слушателей webRequest Chrome принимает, только если расширению доступен хотя
// бы один сайт, иначе пишет ошибку. Подписаться позже, когда доступ появится,
// нельзя: событие, которое разбудило worker, пропало бы. Поэтому в manifest.json
// указан https://seif.invalid — такого сайта не может быть (RFC 2606).
import { matches, pattern } from './site.js';

const answered = new Set(); // запросы, на которые пароль уже отправлен
const pending = new Map(); // номер → открытое окно входа и его запрос

const pages = { urls: ['http://*/*', 'https://*/*'], types: ['main_frame'] };

// startAuth вызывается сразу при запуске worker: так требует Chrome.
export function startAuth(call) {
  const ask = (d, reply) => {
    credentials(d, call).then(
      (c) => reply(c ? { authCredentials: c } : {}), // {} — обычное окошко Chrome
      () => reply({}),
    );
  };
  // Вкладку закрыли или открыли в ней другой адрес: окно входа уже не нужно.
  const over = (d) => {
    answered.delete(d.requestId);
    for (const p of pending.values()) if (p.requestId === d.requestId) p.finish(null);
  };
  const { onAuthRequired, onCompleted, onErrorOccurred } = chrome.webRequest;
  onAuthRequired.addListener(ask, pages, ['asyncBlocking']);
  for (const event of [onCompleted, onErrorOccurred]) event.addListener(over, pages);
  chrome.windows.onRemoved.addListener((id) => {
    for (const p of pending.values()) if (p.windowId === id) p.finish(null);
  });

  // Доступ выдали: повторить запрос, на котором появилось окошко.
  chrome.permissions.onAdded.addListener(async () => {
    const [tab] = await chrome.tabs.query({ active: true, lastFocusedWindow: true });
    const origin = pattern(tab?.url);
    if (origin && await chrome.permissions.contains({ origins: [origin] })) await chrome.tabs.reload(tab.id);
  });
}

async function credentials(d, call) {
  const origin = pattern(d.url);
  if (d.isProxy || !/^(basic|digest)$/i.test(d.scheme) || d.tabId < 0 || d.documentLifecycle === 'prerender') return null;
  if (answered.has(d.requestId)) return null; // пароль не подошёл
  if (!origin || !(await chrome.permissions.contains({ origins: [origin] }))) return null;

  const { unlocked, noVault } = await call({ op: 'status' });
  if (noVault) return null;
  let entry;
  if (unlocked) {
    const found = await matches(call, d.url);
    if (!found.length) return null;
    if (found.length === 1) entry = found[0].id;
  }
  entry ??= await choose(d);
  if (!entry) return null;
  const r = await call({ op: 'fill', entry, tabUrl: d.url });
  answered.add(d.requestId);
  return { username: r.username ?? '', password: r.password ?? '' };
}

// choose открывает окно, где вводят мастер-пароль или выбирают запись.
function choose(d) {
  return new Promise((resolve) => {
    const id = crypto.randomUUID();
    const p = { url: d.url, requestId: d.requestId, windowId: null };
    p.finish = (entry) => {
      if (!pending.delete(id)) return;
      if (p.windowId !== null) chrome.windows.remove(p.windowId).catch(() => {});
      resolve(entry);
    };
    pending.set(id, p);
    chrome.windows.create({ url: `login.html#${id}`, type: 'popup', width: 420, height: 380 }).then((w) => {
      p.windowId = w.id;
      if (!pending.has(id)) chrome.windows.remove(w.id).catch(() => {});
    }, () => p.finish(null));
  });
}

// onLogin отвечает окну входа: что за сайт, а затем принимает выбор.
export function onLogin(req) {
  const p = pending.get(req.login);
  if (p && req.entry) p.finish(req.entry);
  return p ? { url: p.url } : {};
}
