package webview

import (
	"errors"
	"os"
	"os/signal"
	"runtime"
	"structs"
	"syscall"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

type (
	size struct {
		_             structs.HostLayout
		Width, Height float64
	}
	// На ARM purego передаёт в регистрах только вложенные структуры одного вида,
	// поэтому координаты — отдельная структура, как NSPoint.
	point struct {
		_    structs.HostLayout
		X, Y float64
	}
	rect struct {
		_      structs.HostLayout
		Origin point
		Size   size
	}
)

var sel = objc.RegisterName

func class(name string) objc.ID { return objc.ID(objc.GetClass(name)) }

func text(s string) objc.ID { return class("NSString").Send(sel("stringWithUTF8String:"), s) }

// Window — окно с одной страницей.
type Window struct {
	calls
	app, window, view, scripts, delegate objc.ID
	ready                                bool
	done                                 func()
}

// New создаёт окно. Вызывать в главном потоке.
func New(o Options) (*Window, error) {
	for _, name := range []string{"Cocoa", "WebKit"} {
		if _, err := purego.Dlopen("/System/Library/Frameworks/"+name+".framework/"+name, purego.RTLD_GLOBAL|purego.RTLD_NOW); err != nil {
			return nil, err
		}
	}
	class("NSAutoreleasePool").Send(sel("new")) // для объектов, созданных до начала цикла событий
	w := &Window{app: class("NSApplication").Send(sel("sharedApplication"))}
	w.app.Send(sel("setActivationPolicy:"), 0) // обычная программа со значком в Dock

	cls, err := objc.RegisterClass("SeifDelegate", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{
		{Cmd: sel("seifDrain:"), Fn: func(_ objc.ID, _ objc.SEL, _ objc.ID) { w.drain() }},
		{Cmd: sel("applicationShouldTerminateAfterLastWindowClosed:"), Fn: func(_ objc.ID, _ objc.SEL, _ objc.ID) bool { return true }},
		{Cmd: sel("applicationWillTerminate:"), Fn: func(_ objc.ID, _ objc.SEL, _ objc.ID) {
			if w.done != nil {
				w.done()
			}
		}},
		{Cmd: sel("userContentController:didReceiveScriptMessage:"), Fn: func(_ objc.ID, _ objc.SEL, _, message objc.ID) {
			if js := w.call(objc.Send[string](message.Send(sel("body")), sel("UTF8String"))); js != "" {
				w.Eval(js)
			}
		}},
		// Без этого метода кнопка выбора файла на странице ничего не делает.
		{Cmd: sel("webView:runOpenPanelWithParameters:initiatedByFrame:completionHandler:"), Fn: func(_ objc.ID, _ objc.SEL, _, _, _, reply objc.ID) {
			panel := class("NSOpenPanel").Send(sel("openPanel"))
			var files objc.ID
			if objc.Send[int](panel, sel("runModal")) == 1 {
				files = panel.Send(sel("URLs"))
			}
			invoke(reply, uintptr(files))
		}},
	})
	if err != nil {
		return nil, err
	}
	w.delegate = objc.ID(cls).Send(sel("new"))
	w.app.Send(sel("setDelegate:"), w.delegate)
	w.menu(o.Title, o.Menu)

	config := class("WKWebViewConfiguration").Send(sel("new"))
	// Страница хранится только в памяти: ни кэша, ни истории на диске.
	config.Send(sel("setWebsiteDataStore:"), class("WKWebsiteDataStore").Send(sel("nonPersistentDataStore")))
	w.scripts = config.Send(sel("userContentController"))
	w.scripts.Send(sel("addScriptMessageHandler:name:"), w.delegate, text("seif"))

	frame := rect{Size: size{Width: float64(o.Width), Height: float64(o.Height)}}
	w.view = class("WKWebView").Send(sel("alloc")).Send(sel("initWithFrame:configuration:"), frame, config)
	if w.view == 0 {
		return nil, errors.New("WKWebView is not available")
	}
	w.view.Send(sel("setUIDelegate:"), w.delegate)

	const style = 1 | 2 | 4 | 8 // заголовок, закрытие, сворачивание, изменение размера
	w.window = class("NSWindow").Send(sel("alloc")).Send(sel("initWithContentRect:styleMask:backing:defer:"), frame, style, 2, false)
	w.window.Send(sel("setReleasedWhenClosed:"), false)
	w.window.Send(sel("setContentMinSize:"), size{Width: float64(o.MinWidth), Height: float64(o.MinHeight)})
	w.window.Send(sel("setContentView:"), w.view)
	w.window.Send(sel("center"))
	w.SetTitle(o.Title)
	return w, nil
}

// menu нужно не только для вида: Cmd+C, Cmd+V и Cmd+Q работают через него.
func (w *Window) menu(title string, m Menu) {
	type item struct{ title, action, key string }
	bar := class("NSMenu").Send(sel("new"))
	add := func(title string, items ...item) {
		sub := class("NSMenu").Send(sel("alloc")).Send(sel("initWithTitle:"), text(title))
		for _, i := range items {
			if i.action == "" {
				sub.Send(sel("addItem:"), class("NSMenuItem").Send(sel("separatorItem")))
				continue
			}
			sub.Send(sel("addItemWithTitle:action:keyEquivalent:"), text(i.title), sel(i.action), text(i.key))
		}
		top := class("NSMenuItem").Send(sel("new"))
		top.Send(sel("setSubmenu:"), sub)
		bar.Send(sel("addItem:"), top)
	}
	add(title, item{m.Quit, "terminate:", "q"})
	add(m.Edit, item{m.Undo, "undo:", "z"}, item{m.Redo, "redo:", "Z"}, item{},
		item{m.Cut, "cut:", "x"}, item{m.Copy, "copy:", "c"}, item{m.Paste, "paste:", "v"}, item{m.SelectAll, "selectAll:", "a"})
	w.app.Send(sel("setMainMenu:"), bar)
}

// invoke вызывает блок Objective-C с одним аргументом. Указатель на функцию
// лежит в блоке после isa и двух int32.
func invoke(block objc.ID, arg uintptr) {
	p := *(*unsafe.Pointer)(unsafe.Pointer(&block))
	purego.SyscallN(*(*uintptr)(unsafe.Add(p, 16)), uintptr(block), arg)
}

// Bind делает функцию доступной странице. Вызывать до SetHtml.
func (w *Window) Bind(name string, f any) error { return w.bind(name, f) }

// Dispatch выполняет f в потоке окна.
func (w *Window) Dispatch(f func()) {
	w.push(f)
	w.delegate.Send(sel("performSelectorOnMainThread:withObject:waitUntilDone:"), sel("seifDrain:"), objc.ID(0), false)
}

// Eval выполняет скрипт на странице.
func (w *Window) Eval(js string) {
	w.view.Send(sel("evaluateJavaScript:completionHandler:"), text(js), objc.ID(0))
}

// SetTitle меняет заголовок окна.
func (w *Window) SetTitle(title string) { w.window.Send(sel("setTitle:"), text(title)) }

// SetHtml загружает страницу.
func (w *Window) SetHtml(html string) {
	if !w.ready {
		w.ready = true
		js := w.script("window.webkit.messageHandlers.seif.postMessage($)")
		script := class("WKUserScript").Send(sel("alloc")).Send(sel("initWithSource:injectionTime:forMainFrameOnly:"), text(js), 0, true)
		w.scripts.Send(sel("addUserScript:"), script)
	}
	w.view.Send(sel("loadHTMLString:baseURL:"), text(html), objc.ID(0))
}

// Run показывает окно. Когда его закроют, вызывает done и завершает программу:
// управление из NSApplication обратно не возвращается.
func (w *Window) Run(done func()) {
	w.done = done
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	go func() {
		<-stop
		w.Dispatch(func() { w.app.Send(sel("terminate:"), objc.ID(0)) })
	}()
	w.window.Send(sel("makeKeyAndOrderFront:"), objc.ID(0))
	w.window.Send(sel("makeFirstResponder:"), w.view)
	w.app.Send(sel("activateIgnoringOtherApps:"), true)
	w.app.Send(sel("run"))
	runtime.KeepAlive(w)
}
