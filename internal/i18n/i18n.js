// Перевод страниц. dictionary — словарь «русская строка → перевод».
let dictionary = {};

function t(source, ...args) {
  return (dictionary[source] ?? source).replace(/\{(\d)\}/g, (all, i) => (i in args ? args[i] : all));
}

// localize переводит готовую разметку: тексты и подписи полей.
function localize(lang, words) {
  dictionary = words;
  document.documentElement.lang = lang;
  const translate = (text) => {
    const source = text.trim().replace(/\s+/g, ' ');
    return source in dictionary ? text.replace(text.trim(), () => dictionary[source]) : text;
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
}
