package webview

import (
	"errors"
	"fmt"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"unsafe"

	"github.com/ebitengine/purego"

	"seif/internal/i18n"
)

type ptr = uintptr

// Функции GTK 3, GLib, WebKitGTK и JavaScriptCore.
var (
	gtkInitCheck      func(argc, argv ptr) bool
	gtkWindowNew      func(kind int32) ptr
	gtkWindowTitle    func(w ptr, title string)
	gtkWindowSize     func(w ptr, width, height int32)
	gtkWindowPosition func(w ptr, position int32)
	gtkWindowIcon     func(name string)
	gtkSizeRequest    func(w ptr, width, height int32)
	gtkAdd            func(w, child ptr)
	gtkShowAll        func(w ptr)
	gtkGrabFocus      func(w ptr)
	gtkMain           func()
	gtkMainQuit       func()
	gSetPrgname       func(name string)
	gIdleAdd          func(f, data ptr) uint32
	gSignalConnect    func(object ptr, name string, f, data, destroy ptr, flags int32) uint64
	gFree             func(p ptr)

	contextNew     func() ptr
	viewNewContext func(context ptr) ptr
	viewManager    func(view ptr) ptr
	viewLoadHTML   func(view ptr, html string, base ptr)
	viewEval       func(view ptr, js string, length int64, world, source, cancel, done, data ptr)
	viewEvalOld    func(view ptr, js string, cancel, done, data ptr)
	managerHandler func(manager ptr, name string) bool
	managerScript  func(manager, script ptr)
	scriptNew      func(text string, frames, when int32, allow, block ptr) ptr
	resultValue    func(result ptr) ptr
	valueString    func(value ptr) ptr

	sigaction func(signal int32, set, old *[152]byte) int32
)

// Window — окно с одной страницей.
type Window struct {
	calls
	window, view, manager ptr
	idle                  ptr
	ready                 bool
}

func open(names ...string) (ptr, error) {
	var first error
	for _, name := range names {
		lib, err := purego.Dlopen(name, purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err == nil {
			return lib, nil
		}
		if first == nil {
			first = err
		}
	}
	return 0, first
}

// New создаёт окно. Вызывать в главном потоке.
func New(o Options) (*Window, error) {
	// Библиотека 4.0 нужна дистрибутивам, где 4.1 ещё нет.
	webkit, err := open("libwebkit2gtk-4.1.so.0", "libwebkit2gtk-4.0.so.37")
	if err != nil {
		return nil, fmt.Errorf("%s\n%w", i18n.T("window.error.no_webkit"), err)
	}
	gtk, err := open("libgtk-3.so.0")
	if err != nil {
		return nil, err
	}
	libc, err := open("libc.so.6")
	if err != nil {
		return nil, err
	}
	for name, f := range map[string]any{
		"gtk_init_check": &gtkInitCheck, "gtk_window_new": &gtkWindowNew, "gtk_window_set_title": &gtkWindowTitle,
		"gtk_window_set_default_size": &gtkWindowSize, "gtk_window_set_position": &gtkWindowPosition,
		"gtk_window_set_default_icon_name": &gtkWindowIcon, "gtk_widget_set_size_request": &gtkSizeRequest,
		"gtk_container_add": &gtkAdd, "gtk_widget_show_all": &gtkShowAll, "gtk_widget_grab_focus": &gtkGrabFocus,
		"gtk_main": &gtkMain, "gtk_main_quit": &gtkMainQuit, "g_set_prgname": &gSetPrgname, "g_idle_add": &gIdleAdd,
		"g_signal_connect_data": &gSignalConnect, "g_free": &gFree,
	} {
		purego.RegisterLibFunc(f, gtk, name)
	}
	for name, f := range map[string]any{
		"webkit_web_context_new_ephemeral":                            &contextNew,
		"webkit_web_view_new_with_context":                            &viewNewContext,
		"webkit_web_view_get_user_content_manager":                    &viewManager,
		"webkit_web_view_load_html":                                   &viewLoadHTML,
		"webkit_user_content_manager_register_script_message_handler": &managerHandler,
		"webkit_user_content_manager_add_script":                      &managerScript,
		"webkit_user_script_new":                                      &scriptNew,
		"webkit_javascript_result_get_js_value":                       &resultValue,
		"jsc_value_to_string":                                         &valueString,
	} {
		purego.RegisterLibFunc(f, webkit, name)
	}
	if _, err := purego.Dlsym(webkit, "webkit_web_view_evaluate_javascript"); err == nil {
		purego.RegisterLibFunc(&viewEval, webkit, "webkit_web_view_evaluate_javascript")
	} else { // WebKitGTK старше 2.40
		purego.RegisterLibFunc(&viewEvalOld, webkit, "webkit_web_view_run_javascript")
	}
	purego.RegisterLibFunc(&sigaction, libc, "sigaction")

	gSetPrgname("seif") // по этому имени система находит seif.desktop и значок
	if !gtkInitCheck(0, 0) {
		return nil, errors.New(i18n.T("window.error.no_display"))
	}
	gtkWindowIcon("seif")

	w := &Window{}
	w.idle = purego.NewCallback(func(ptr) ptr { w.drain(); return 0 })
	w.window = gtkWindowNew(0)
	gtkWindowTitle(w.window, o.Title)
	gtkWindowSize(w.window, int32(o.Width), int32(o.Height)) // #nosec G115 -- размеры окна заданы в коде
	gtkWindowPosition(w.window, 1)                           // по центру
	// Страница хранится только в памяти: ни кэша, ни истории на диске.
	w.view = viewNewContext(contextNew())
	gtkSizeRequest(w.view, int32(o.MinWidth), int32(o.MinHeight)) // #nosec G115 -- размеры окна заданы в коде
	w.manager = viewManager(w.view)

	message := purego.NewCallback(func(_, result, _ ptr) ptr {
		p := valueString(resultValue(result))
		text := goString(p)
		gFree(p)
		if js := w.call(text); js != "" {
			w.Eval(js)
		}
		return 0
	})
	gSignalConnect(w.manager, "script-message-received::seif", message, 0, 0, 0)
	if !managerHandler(w.manager, "seif") {
		return nil, errors.New("webkit: cannot register the message handler")
	}
	closed := purego.NewCallback(func(_, _ ptr) ptr { gtkMainQuit(); return 0 })
	gSignalConnect(w.window, "destroy", closed, 0, 0, 0)
	gtkAdd(w.window, w.view)
	return w, nil
}

// Bind делает функцию доступной странице. Вызывать до SetHtml.
func (w *Window) Bind(name string, f any) error { return w.bind(name, f) }

// Dispatch выполняет f в потоке окна.
func (w *Window) Dispatch(f func()) {
	w.push(f)
	gIdleAdd(w.idle, 0)
}

// Eval выполняет скрипт на странице.
func (w *Window) Eval(js string) {
	if viewEval != nil {
		viewEval(w.view, js, -1, 0, 0, 0, 0, 0)
		return
	}
	viewEvalOld(w.view, js, 0, 0, 0)
}

// SetTitle меняет заголовок окна.
func (w *Window) SetTitle(title string) { gtkWindowTitle(w.window, title) }

// SetHtml загружает страницу.
func (w *Window) SetHtml(html string) {
	if !w.ready {
		w.ready = true
		js := w.script("window.webkit.messageHandlers.seif.postMessage($)")
		managerScript(w.manager, scriptNew(js, 1, 0, 0, 0)) // только главная страница, до её скриптов
	}
	viewLoadHTML(w.view, html, 0)
}

// Run показывает окно и ждёт, пока его закроют, затем вызывает done.
func (w *Window) Run(done func()) {
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	go func() {
		<-stop
		w.Dispatch(gtkMainQuit)
	}()
	gtkShowAll(w.window)
	gtkGrabFocus(w.view)
	fixSignals()
	gtkMain()
	done()
}

// fixSignals просит ядро выполнять чужие обработчики сигналов на отдельном
// стеке. WebKit этого не делает, а Go без этого аварийно завершает программу.
func fixSignals() {
	const onStack = 0x08000000
	const flags = 136 // место sa_flags в struct sigaction у glibc, amd64 и arm64
	if runtime.GOARCH != "amd64" && runtime.GOARCH != "arm64" {
		return
	}
	for s := int32(1); s < 32; s++ {
		var a [152]byte
		if sigaction(s, nil, &a) != 0 {
			continue
		}
		handler := *(*uintptr)(unsafe.Pointer(&a[0]))
		f := (*uint32)(unsafe.Pointer(&a[flags]))
		if handler > 1 && *f&onStack == 0 {
			*f |= onStack
			sigaction(s, &a, nil)
		}
	}
}

func goString(p ptr) string {
	if p == 0 {
		return ""
	}
	// Память принадлежит C, сборщик мусора её не двигает.
	base := *(*unsafe.Pointer)(unsafe.Pointer(&p))
	n := 0
	for *(*byte)(unsafe.Add(base, n)) != 0 {
		n++
	}
	return string(unsafe.Slice((*byte)(base), n))
}
