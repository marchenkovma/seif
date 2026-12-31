// Хранилище расширения в IndexedDB. Всё, что связано с паролями, зашифровано:
//   vault   файл базы целиком (Uint8Array)
//   backup  { name, bytes } — предыдущая версия базы
//   dirty   true, если после последней копии в файл база менялась
function store(mode, action) {
  return new Promise((resolve, reject) => {
    const open = indexedDB.open('seif', 1);
    open.onupgradeneeded = () => open.result.createObjectStore('kv');
    open.onerror = () => reject(open.error);
    open.onsuccess = () => {
      // strict: ответ приходит, когда данные уже на диске.
      const tx = open.result.transaction('kv', mode, { durability: 'strict' });
      const req = action(tx.objectStore('kv'));
      tx.oncomplete = () => { open.result.close(); resolve(req?.result); };
      tx.onabort = () => { open.result.close(); reject(tx.error); };
    };
  });
}

export const load = (key) => store('readonly', (s) => s.get(key));
export const markSaved = () => store('readwrite', (s) => s.put(false, 'dirty'));

// saveVault одной транзакцией заменяет базу и сохраняет предыдущую версию.
export const saveVault = (bytes, dirty) => store('readwrite', (s) => {
  const old = s.get('vault');
  old.onsuccess = () => {
    if (old.result) s.put({ name: 'notes.dat', bytes: old.result }, 'backup');
    s.put(bytes, 'vault');
    s.put(dirty, 'dirty');
    // Ссылки на файл из версии 0.5 больше не нужны.
    s.delete('file');
    s.delete('new');
  };
});
