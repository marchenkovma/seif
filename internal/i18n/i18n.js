// Перевод страниц. dictionary — словарь «ключ → текст».
let dictionary = {};

function t(key, ...args) {
  return (dictionary[key] ?? key).replace(/\{(\d)\}/g, (all, i) => (i in args ? args[i] : all));
}

// localize заменяет ключи в разметке текстами: надписи и подписи полей.
function localize(lang, words) {
  dictionary = words;
  document.documentElement.lang = lang;
  const translate = (text) => {
    const key = text.trim();
    return key in dictionary ? text.replace(key, () => dictionary[key]) : text;
  };
  const texts = document.createTreeWalker(document.documentElement, NodeFilter.SHOW_TEXT);
  while (texts.nextNode()) {
    const node = texts.currentNode;
    if (!/^(SCRIPT|STYLE)$/.test(node.parentNode.nodeName)) {
      const text = translate(node.data);
      if (text !== node.data) node.data = text;
    }
  }
  for (const name of ['placeholder', 'aria-label']) {
    for (const el of document.querySelectorAll(`[${name}]`)) el.setAttribute(name, translate(el.getAttribute(name)));
  }
  // Кнопкам со значком вместо текста — та же подсказка при наведении.
  for (const el of document.querySelectorAll('button[aria-label]')) el.title = el.ariaLabel;
}
