//go:build linux || darwin

// Package webview открывает окно с одной страницей: WebKitGTK в Linux,
// WKWebView в macOS. Библиотеки системы вызываются напрямую через purego,
// поэтому для сборки не нужен компилятор C.
package webview

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"
)

// Options — вид окна.
type Options struct {
	Title               string
	Width, Height       int
	MinWidth, MinHeight int
	Menu                Menu // только macOS
}

// Menu — подписи меню. Без него в macOS не работают Cmd+C и Cmd+V.
type Menu struct{ Quit, Edit, Undo, Redo, Cut, Copy, Paste, SelectAll string }

// calls хранит функции, которые вызывает страница, и очередь главного потока.
type calls struct {
	mu    sync.Mutex
	funcs map[string]reflect.Value
	queue []func()
}

// script создаёт на странице функции с именами из Bind. Каждая возвращает
// Promise. send — выражение, которое отправляет строку программе.
func (c *calls) script(send string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	names := make([]string, 0, len(c.funcs))
	for name := range c.funcs {
		names = append(names, name)
	}
	list, _ := json.Marshal(names)
	return `(() => {
  const waiting = new Map(); let last = 0;
  Object.defineProperty(window, 'seifDone', { value: (id, ok, value) => { const w = waiting.get(id); waiting.delete(id); if (w) w[ok ? 0 : 1](value); } });
  for (const method of ` + string(list) + `) {
    window[method] = (...params) => new Promise((yes, no) => { const id = ++last; waiting.set(id, [yes, no]); ` + strings.Replace(send, "$", "JSON.stringify({ id, method, params })", 1) + `; });
  }
})();`
}

func (c *calls) bind(name string, f any) error {
	v := reflect.ValueOf(f)
	if v.Kind() != reflect.Func {
		return errors.New("only functions can be bound")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.funcs == nil {
		c.funcs = map[string]reflect.Value{}
	}
	c.funcs[name] = v
	return nil
}

// call выполняет запрос страницы и возвращает скрипт с ответом.
func (c *calls) call(message string) string {
	var m struct {
		ID     int               `json:"id"`
		Method string            `json:"method"`
		Params []json.RawMessage `json:"params"`
	}
	if json.Unmarshal([]byte(message), &m) != nil {
		return ""
	}
	value, err := c.invoke(m.Method, m.Params)
	if err != nil {
		value = err.Error()
	}
	text, e := json.Marshal(value)
	if e != nil {
		text = []byte("null")
	}
	return fmt.Sprintf("window.seifDone?.(%d,%t,%s)", m.ID, err == nil, text)
}

func (c *calls) invoke(name string, params []json.RawMessage) (value any, err error) {
	c.mu.Lock()
	f, ok := c.funcs[name]
	c.mu.Unlock()
	if !ok || f.Type().NumIn() != len(params) {
		return nil, errors.New("unknown call")
	}
	args := make([]reflect.Value, len(params))
	for i, p := range params {
		arg := reflect.New(f.Type().In(i))
		if err := json.Unmarshal(p, arg.Interface()); err != nil {
			return nil, err
		}
		args[i] = arg.Elem()
	}
	for _, out := range f.Call(args) {
		if e, ok := out.Interface().(error); ok {
			err = e
		} else if out.Type() != reflect.TypeFor[error]() {
			value = out.Interface()
		}
	}
	return value, err
}

func (c *calls) push(f func()) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.queue = append(c.queue, f)
}

// drain выполняет отложенное. Вызывать в потоке окна.
func (c *calls) drain() {
	c.mu.Lock()
	queue := c.queue
	c.queue = nil
	c.mu.Unlock()
	for _, f := range queue {
		f()
	}
}
