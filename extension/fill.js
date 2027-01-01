// fillForm выполняется внутри страницы, поэтому не должна ссылаться
// ни на что снаружи. Возвращает, что удалось заполнить.
export function fillForm(origin, username, password) {
  if (location.origin !== origin) return 'moved';

  const usable = (el) => {
    const box = el.getBoundingClientRect();
    return !el.disabled && !el.readOnly && box.width > 1 && box.height > 1
      && el.checkVisibility({ opacityProperty: true, visibilityProperty: true });
  };
  const set = (el, value) => {
    el.focus();
    // Родной setter нужен, чтобы изменение заметили React и Vue.
    Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value').set.call(el, value);
    el.dispatchEvent(new Event('input', { bubbles: true }));
    el.dispatchEvent(new Event('change', { bubbles: true }));
  };

  const inputs = [...document.querySelectorAll('input')].filter(usable);
  const isText = (el) => ['text', 'email', 'tel'].includes(el.type);
  const pass = inputs.find((el) => el.type === 'password' && el.autocomplete !== 'new-password');
  if (pass) {
    const before = inputs.slice(0, inputs.indexOf(pass)).filter((el) => isText(el) && el.form === pass.form);
    const user = before.findLast((el) => /username|email/.test(el.autocomplete)) ?? before.at(-1);
    if (user && username) set(user, username);
    if (password) set(pass, password);
    return user && username ? 'both' : 'password';
  }
  // Вход в два шага: сначала страница только с логином.
  const user = inputs.find((el) => isText(el)
    && (/username|email/.test(el.autocomplete) || /login|user|email/i.test(`${el.name} ${el.id}`)));
  if (user && username) {
    set(user, username);
    return 'username';
  }
  return 'none';
}

// fillTab заполняет запись на вкладке. Только основной документ:
// во встроенные рамки пароль не попадает.
export async function fillTab(call, tabId, tabUrl, entry) {
  const r = await call({ op: 'fill', entry, tabUrl });
  const [res] = await chrome.scripting.executeScript({
    target: { tabId },
    func: fillForm,
    args: [new URL(tabUrl).origin, r.username ?? '', r.password ?? ''],
  });
  return res.result;
}
