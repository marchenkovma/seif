importScripts('wasm_exec.js');

const ready = new Promise((resolve) => { self.seifReady = resolve; });
const go = new Go();
const started = WebAssembly.instantiateStreaming(fetch('seif.wasm'), go.importObject)
  .then(({ instance }) => { go.run(instance); return ready; });

// Запросы выполняются строго по очереди: offscreen.js сопоставляет ответы по порядку.
let queue = started;
self.onmessage = ({ data: { req, file } }) => {
  queue = queue.then(() => {
    let r;
    try {
      r = JSON.parse(self.seifCall(JSON.stringify(req), file));
    } catch (e) {
      r = { error: `Core failure: ${e.message}`, unlocked: false };
    }
    self.postMessage(r);
  }, (e) => self.postMessage({ error: `Core did not start: ${e.message}`, unlocked: false }));
};
