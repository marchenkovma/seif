//go:build windows

package main

import (
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"seif/internal/i18n"
)

var (
	user32 = windows.NewLazySystemDLL("user32.dll")
	gdi32  = windows.NewLazySystemDLL("gdi32.dll")

	setTimer          = user32.NewProc("SetTimer")
	killTimer         = user32.NewProc("KillTimer")
	enumThreadWindows = user32.NewProc("EnumThreadWindows")
	isWindowVisible   = user32.NewProc("IsWindowVisible")
	getClientRect     = user32.NewProc("GetClientRect")
	getDCEx           = user32.NewProc("GetDCEx")
	releaseDC         = user32.NewProc("ReleaseDC")
	fillRect          = user32.NewProc("FillRect")
	drawText          = user32.NewProc("DrawTextW")

	createSolidBrush = gdi32.NewProc("CreateSolidBrush")
	createFont       = gdi32.NewProc("CreateFontW")
	selectObject     = gdi32.NewProc("SelectObject")
	deleteObject     = gdi32.NewProc("DeleteObject")
	setTextColor     = gdi32.NewProc("SetTextColor")
	setBkMode        = gdi32.NewProc("SetBkMode")
)

type rect struct{ left, top, right, bottom int32 }

// splash показывает «Открываю Сейф…», пока запускается Edge. Страницы в это
// время ещё нет, а окно создаёт библиотека, поэтому надпись рисует таймер
// главного потока. Возвращает функцию, которая его останавливает.
func splash(px func(int) int) (stop func()) {
	// Цвета как --bg и --dim в internal/window/ui/app.css, порядок BGR.
	back, ink := uintptr(0xFFFFFF), uintptr(0x70645B)
	edge := "0xFFFFFFFF"
	if darkTheme() {
		back, ink = 0x241F1B, 0xB0A49A
		edge = "0xFF1B1F24"
	}
	// Edge до загрузки страницы закрашивает окно этим цветом, а не белым.
	os.Setenv("WEBVIEW2_DEFAULT_BACKGROUND_COLOR", edge)

	size := -px(18) // отрицательная высота — размер букв, а не строки
	font, _, _ := createFont.Call(uintptr(size), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 5, 0,
		uintptr(unsafe.Pointer(wide("Segoe UI"))))
	brush, _, _ := createSolidBrush.Call(back)
	text := windows.StringToUTF16(i18n.T("window.opening"))

	var hwnd uintptr
	find := windows.NewCallback(func(h, _ uintptr) uintptr {
		if ok, _, _ := isWindowVisible.Call(h); ok == 0 {
			return 1 // искать дальше
		}
		hwnd = h
		return 0
	})
	draw := windows.NewCallback(func(_, _, _, _ uintptr) uintptr {
		if hwnd == 0 {
			enumThreadWindows.Call(uintptr(windows.GetCurrentThreadId()), find, 0)
		}
		if hwnd == 0 {
			return 0
		}
		const cache, clipChildren = 0x2, 0x8 // поверх Edge не рисовать
		dc, _, _ := getDCEx.Call(hwnd, 0, cache|clipChildren)
		if dc == 0 {
			return 0
		}
		defer releaseDC.Call(hwnd, dc)
		var r rect
		getClientRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
		fillRect.Call(dc, uintptr(unsafe.Pointer(&r)), brush)
		old, _, _ := selectObject.Call(dc, font)
		setTextColor.Call(dc, ink)
		setBkMode.Call(dc, 1) // прозрачный фон букв
		const center, vcenter, singleLine = 0x1, 0x4, 0x20
		drawText.Call(dc, uintptr(unsafe.Pointer(&text[0])), uintptr(len(text)-1),
			uintptr(unsafe.Pointer(&r)), center|vcenter|singleLine)
		selectObject.Call(dc, old)
		return 0
	})
	timer, _, _ := setTimer.Call(0, 0, 50, draw)
	return func() {
		killTimer.Call(0, timer)
		deleteObject.Call(font)
		deleteObject.Call(brush)
	}
}

// darkTheme сообщает, выбрана ли в Windows тёмная тема приложений.
func darkTheme() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER,
		`Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	light, _, err := k.GetIntegerValue("AppsUseLightTheme")
	return err == nil && light == 0
}
