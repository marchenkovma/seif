// Окно входа на сайт, который спрашивает пароль окошком браузера.
// Если его закрыть, появится обычное окошко Chrome.
import { t } from './i18n.js';
import { call } from './backend.js';
import { matches } from './site.js';

const $ = (id) => document.getElementById(id);
const id = location.hash.slice(1);
const { url } = await chrome.runtime.sendMessage({ login: id });
if (!url) window.close();

const pick = (entry) => chrome.runtime.sendMessage({ login: id, entry });

async function next() {
  const found = await matches(call, url);
  if (!found.length) return window.close();
  if (found.length === 1) return pick(found[0].id);
  $('unlock').hidden = true;
  $('choice').hidden = false;
  $('list').replaceChildren(...found.map((it) => {
    const li = document.createElement('li');
    const b = document.createElement('button');
    b.type = 'button';
    b.textContent = [it.title, it.username].filter(Boolean).join(' · ');
    b.addEventListener('click', () => pick(it.id));
    li.append(b);
    return li;
  }));
  $('list').querySelector('button').focus();
}

function fail(e) {
  $('status').textContent = e.message;
  $('status').classList.add('error');
  $('unlock').hidden = false;
  $('choice').hidden = true;
  $('master').focus();
}

$('unlock').addEventListener('submit', async (ev) => {
  ev.preventDefault();
  const button = $('unlock').querySelector('button');
  const password = $('master').value;
  $('master').value = '';
  $('status').classList.remove('error');
  $('status').textContent = t('Проверяю пароль…');
  button.disabled = true;
  button.ariaBusy = 'true';
  try {
    await call({ op: 'unlock', password });
    $('status').textContent = '';
    await next();
  } catch (e) {
    fail(e);
  }
  button.disabled = false;
  button.ariaBusy = 'false';
});
$('manual').addEventListener('click', () => window.close());

if (url) {
  $('site').textContent = t('Сайт {0} просит логин и пароль', new URL(url).host);
  try {
    if ((await call({ op: 'status' })).unlocked) await next();
    else {
      $('unlock').hidden = false;
      $('master').focus();
    }
  } catch (e) {
    fail(e);
  }
}
