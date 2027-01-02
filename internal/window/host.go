package window

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"

	"seif/internal/agent"
	"seif/internal/bridge"
	"seif/internal/i18n"
)

// Site — страница проекта. Другие постоянные адреса окно не открывает.
const Site = "https://github.com/marchenkovma/seif"

// View — то, что нужно от окна системы: WebView2 в Windows, WebKitGTK
// в Linux, WKWebView в macOS.
type View interface {
	Bind(name string, f any) error
	Dispatch(f func())
	Eval(js string)
	SetTitle(title string)
	SetHtml(html string)
}

// Host связывает страницу с базой.
type Host struct {
	Agent    *agent.Agent
	Version  string
	Settings string                 // папка, где хранится выбранный язык
	Open     func(address string)   // открыть адрес в браузере
	Chrome   func() (string, error) // подключить Chrome; nil — это делает установщик
}

// Serve загружает страницу и начинает отвечать на её запросы.
func (h Host) Serve(w View) error {
	key := rand.Text()
	page := func() string { return Page(h.Version, key, h.Chrome != nil) }
	calls := map[string]any{
		"seifCall": func(k string, r bridge.Request) {
			if k == key {
				go answer(w, h.Agent, r)
			}
		},
		"seifSite": func(k string) {
			if k == key {
				h.Open(Site)
			}
		},
		// Страница называет запись, а не адрес: открыть произвольный она не может.
		"seifOpen": func(k, entry string) error {
			if k != key {
				return nil
			}
			r := h.Agent.Do(bridge.Request{Op: "get", Entry: entry})
			if r.Error != "" {
				return fmt.Errorf("%s", r.Error)
			}
			address, ok := webAddress(r.Data.URL)
			if !ok {
				return i18n.Error("entry.error.no_site")
			}
			h.Open(address)
			return nil
		},
		"seifLang": func(k, code string) error {
			if k != key {
				return nil
			}
			if err := i18n.Save(h.Settings, code); err != nil {
				return err
			}
			i18n.Use(code)
			// Страница собирается заново, база при этом остаётся открытой.
			w.Dispatch(func() {
				w.SetTitle(i18n.T("app.name"))
				w.SetHtml(page())
			})
			return nil
		},
		"seifChrome": func(k string) (string, error) {
			if k != key || h.Chrome == nil {
				return "", nil
			}
			return h.Chrome()
		},
	}
	for name, f := range calls {
		if err := w.Bind(name, f); err != nil {
			return err
		}
	}
	w.SetHtml(page())
	return nil
}

// webAddress возвращает адрес, который можно отдать браузеру: только http
// и https. Другие схемы могли бы запустить на компьютере что угодно.
func webAddress(raw string) (string, bool) {
	raw = strings.TrimSpace(raw)
	if raw != "" && !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "http" && u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
		return "", false
	}
	return u.String(), true
}

// answer выполняет запрос страницы в фоне, чтобы окно не зависало.
func answer(w View, a *agent.Agent, r bridge.Request) {
	text, err := json.Marshal(a.Do(r)) // #nosec G117 -- пароль отдаётся странице по действию пользователя
	if err != nil {
		text, _ = json.Marshal(bridge.Response{Error: "cannot encode the reply"}) // #nosec G117 -- здесь только текст ошибки
	}
	done := make(chan struct{})
	w.Dispatch(func() {
		w.Eval(fmt.Sprintf("seifAnswer(%d,%s)", r.ID, text))
		close(done)
	})
	// Пока окно перетаскивают, Windows теряет сообщения потоку.
	// Напоминаем, пока ответ не дойдёт.
	for {
		select {
		case <-done:
			return
		case <-time.After(300 * time.Millisecond):
			w.Dispatch(func() {})
		}
	}
}
