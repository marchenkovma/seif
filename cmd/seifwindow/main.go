//go:build windows

// seif-window — Сейф в обычном окне. Окно рисует Microsoft Edge WebView2,
// база и ключ остаются в этой программе. Файл базы общий с seif.exe.
package main

import (
	"crypto/rand"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/jchv/go-webview2"
	"github.com/jchv/go-webview2/webviewloader"
	"golang.org/x/sys/windows"

	"seif/internal/agent"
	"seif/internal/bridge"
	"seif/internal/i18n"
	"seif/internal/vault"
	"seif/internal/window"
)

var version = "dev" // задаёт build-window.sh

const (
	site      = "https://github.com/marchenkovma/seif"
	iconID    = 2 // номер значка в tools/genres
	lockAfter = 5 * time.Minute
	clipFor   = 20 * time.Second
)

// Ограничения для Edge: без масштаба щипком и листания жестом, без отчётов о сбоях (в них попадает память процесса)
// и без фоновых обращений к сети.
const edgeArgs = "--disable-breakpad --disable-background-networking --disable-component-update --disable-sync --disable-pinch --overscroll-history-navigation=0"

// fatalBox показывает сообщения log: консоли у программы нет.
type fatalBox struct{}

func (fatalBox) Write(text []byte) (int, error) {
	windows.MessageBox(0, wide(i18n.T("Окно не открылось.")+"\n\n"+string(text)), wide(i18n.T("Сейф")), windows.MB_ICONERROR)
	return len(text), nil
}

func wide(s string) *uint16 {
	p, _ := windows.UTF16PtrFromString(s)
	return p
}

// Окно и его сообщения живут в одном потоке.
func init() { runtime.LockOSThread() }

func main() {
	settings := filepath.Dir(vault.DefaultPath())
	i18n.Use(i18n.Detect(settings))
	path := flag.String("f", vault.DefaultPath(), i18n.T("Файл базы"))
	lang := flag.String("lang", "", i18n.T("язык: en, ru, de и другие"))
	flag.Parse()
	i18n.Use(*lang)
	log.SetFlags(0)
	log.SetOutput(fatalBox{})

	exe, err := os.Executable()
	if err != nil {
		log.Fatal(err)
	}
	// Без этого файла библиотека загрузила бы его копию прямо из памяти,
	// а так ведут себя вредоносные программы: антивирус может сработать.
	dll := filepath.Join(filepath.Dir(exe), "WebView2Loader.dll")
	if _, err := windows.LoadLibraryEx(dll, 0, windows.LOAD_WITH_ALTERED_SEARCH_PATH); err != nil {
		log.Fatalf("%s\n%v", i18n.T("Рядом с программой должен лежать файл WebView2Loader.dll."), err)
	}
	if v, err := webviewloader.GetInstalledVersion(); err != nil || v == "" {
		log.Fatal(i18n.T("На компьютере нет Microsoft Edge WebView2 Runtime. Установите его с сайта Microsoft."))
	}
	os.Setenv("WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS", edgeArgs)

	dpi, _, _ := windows.NewLazySystemDLL("user32.dll").NewProc("GetDpiForSystem").Call()
	px := func(n int) int { return n * int(max(dpi, 96)) / 96 }
	stop := splash(px)
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		AutoFocus: true,
		DataPath:  filepath.Join(os.Getenv("LOCALAPPDATA"), "SeifWindow"),
		WindowOptions: webview2.WindowOptions{
			Title: i18n.T("Сейф"), Width: uint(px(980)), Height: uint(px(680)), IconId: iconID, Center: true,
		},
	})
	stop()
	if w == nil {
		log.Fatal(i18n.T("Не удалось запустить Microsoft Edge WebView2."))
	}
	w.SetSize(px(720), px(520), webview2.HintMin)

	a := agent.Start(*path, lockAfter, clipFor)
	defer a.Close() // очистить буфер обмена и затереть ключ
	key := rand.Text()
	if err := w.Bind("seifCall", func(k string, r bridge.Request) {
		if k == key {
			go answer(w, a, r)
		}
	}); err != nil {
		log.Fatal(err)
	}
	if err := w.Bind("seifSite", func(k string) {
		if k == key {
			_ = windows.ShellExecute(0, wide("open"), wide(site), nil, nil, windows.SW_SHOWNORMAL)
		}
	}); err != nil {
		log.Fatal(err)
	}
	if err := w.Bind("seifLang", func(k, code string) error {
		if k != key {
			return nil
		}
		if err := i18n.Save(settings, code); err != nil {
			return err
		}
		i18n.Use(code)
		// Страница собирается заново, база при этом остаётся открытой.
		w.Dispatch(func() {
			w.SetTitle(i18n.T("Сейф"))
			w.SetHtml(window.Page(version, key))
		})
		return nil
	}); err != nil {
		log.Fatal(err)
	}
	w.SetHtml(window.Page(version, key))
	w.Run()
}

// answer выполняет запрос страницы в фоне, чтобы окно не зависало.
func answer(w webview2.WebView, a *agent.Agent, r bridge.Request) {
	text, err := json.Marshal(a.Do(r))
	if err != nil {
		text, _ = json.Marshal(bridge.Response{Error: "cannot encode the reply"})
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
