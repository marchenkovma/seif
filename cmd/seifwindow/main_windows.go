// seif-window — Сейф в обычном окне. Окно рисует Microsoft Edge WebView2,
// база и ключ остаются в этой программе. Файл базы общий с seif.exe.
package main

import (
	"flag"
	"log"
	"os"
	"path/filepath"
	"runtime"

	"github.com/jchv/go-webview2"
	"github.com/jchv/go-webview2/webviewloader"
	"golang.org/x/sys/windows"

	"seif/internal/agent"
	"seif/internal/i18n"
	"seif/internal/vault"
	"seif/internal/window"
)

const iconID = 2 // номер значка в tools/genres

// Ограничения для Edge: без масштаба щипком и листания жестом, без отчётов о сбоях (в них попадает память процесса)
// и без фоновых обращений к сети.
const edgeArgs = "--disable-breakpad --disable-background-networking --disable-component-update --disable-sync --disable-pinch --overscroll-history-navigation=0"

// fatalBox показывает сообщения log: консоли у программы нет.
type fatalBox struct{}

func (fatalBox) Write(text []byte) (int, error) {
	windows.MessageBox(0, wide(i18n.T("window.error.failed")+"\n\n"+string(text)), wide(i18n.T("app.name")), windows.MB_ICONERROR)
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
	path := flag.String("f", vault.DefaultPath(), i18n.T("vault.file"))
	lang := flag.String("lang", "", i18n.T("cli.flag.lang"))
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
		log.Fatalf("%s\n%v", i18n.T("window.error.no_loader"), err)
	}
	if v, err := webviewloader.GetInstalledVersion(); err != nil || v == "" {
		log.Fatal(i18n.T("window.error.no_webview"))
	}
	os.Setenv("WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS", edgeArgs)

	dpi, _, _ := windows.NewLazySystemDLL("user32.dll").NewProc("GetDpiForSystem").Call()
	px := func(n int) int { return n * int(max(dpi, 96)) / 96 }
	stop := splash(px)
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		AutoFocus: true,
		DataPath:  filepath.Join(os.Getenv("LOCALAPPDATA"), "SeifWindow"),
		WindowOptions: webview2.WindowOptions{
			Title: i18n.T("app.name"), Width: uint(px(980)), Height: uint(px(680)), IconId: iconID, Center: true,
		},
	})
	stop()
	if w == nil {
		log.Fatal(i18n.T("window.error.webview_start"))
	}
	w.SetSize(px(720), px(520), webview2.HintMin)

	a := agent.Start(*path, lockAfter, clipFor)
	defer a.Close() // очистить буфер обмена и затереть ключ
	host := window.Host{Agent: a, Version: version, Settings: settings, Open: func(address string) {
		_ = windows.ShellExecute(0, wide("open"), wide(address), nil, nil, windows.SW_SHOWNORMAL)
	}}
	if err := host.Serve(w); err != nil {
		log.Fatal(err)
	}
	w.Run()
}
