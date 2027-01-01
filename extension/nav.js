// Правка и настройка открываются вкладкой: окно Сейфа закрывается,
// как только теряет фокус, и введённое в нём пропало бы.
export async function openEditor(params) {
  await chrome.tabs.create({ url: chrome.runtime.getURL(`edit.html?${new URLSearchParams(params)}`) });
  window.close();
}

export async function openSetup(section = '') {
  await chrome.tabs.create({ url: chrome.runtime.getURL(`setup.html${section && `#${section}-section`}`) });
  window.close();
}

export async function openAbout() {
  await chrome.tabs.create({ url: chrome.runtime.getURL('about.html') });
  window.close();
}
