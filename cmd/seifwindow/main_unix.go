//go:build linux || darwin

// seif-window — Сейф в обычном окне. Страницу рисует движок системы:
// WebKitGTK в Linux, WKWebView в macOS. База и ключ остаются в этой программе.
package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"seif/internal/agent"
	"seif/internal/chrome"
	"seif/internal/i18n"
	"seif/internal/vault"
	"seif/internal/webview"
	"seif/internal/window"
)

// Окно и его сообщения живут в одном потоке, в macOS обязательно в главном.
func init() { runtime.LockOSThread() }

func main() {
	settings := filepath.Dir(vault.DefaultPath())
	i18n.Use(i18n.Detect(settings))
	path := flag.String("f", vault.DefaultPath(), i18n.T("vault.file"))
	lang := flag.String("lang", "", i18n.T("cli.flag.lang"))
	show := flag.Bool("version", false, "")
	flag.Parse()
	i18n.Use(*lang)
	if *show {
		fmt.Println("seif-window", version)
		return
	}

	w, err := webview.New(webview.Options{
		Title: i18n.T("app.name"), Width: 980, Height: 680, MinWidth: 720, MinHeight: 520,
		Menu: webview.Menu{
			Quit: i18n.T("action.quit"), Edit: i18n.T("menu.edit"), Undo: i18n.T("menu.undo"), Redo: i18n.T("menu.redo"),
			Cut: i18n.T("menu.cut"), Copy: i18n.T("action.copy"), Paste: i18n.T("menu.paste"), SelectAll: i18n.T("menu.select_all"),
		},
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, i18n.T("window.error.failed"), err)
		os.Exit(1)
	}
	a := agent.Start(*path, lockAfter, clipFor)
	host := window.Host{Agent: a, Version: version, Settings: settings, Open: open, Chrome: chrome.Connect}
	if err := host.Serve(w); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	w.Run(a.Close) // перед выходом очистить буфер обмена и затереть ключ
}

// open отдаёт адрес браузеру по умолчанию. Оболочка не участвует.
func open(address string) {
	name := "xdg-open"
	if runtime.GOOS == "darwin" {
		name = "/usr/bin/open"
	}
	cmd := exec.Command(name, address) // #nosec G204 -- адрес проверен в window.webAddress, оболочки нет
	if cmd.Start() == nil {
		go cmd.Wait()
	}
}
