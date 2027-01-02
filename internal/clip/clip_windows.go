//go:build windows

package clip

import (
	"fmt"
	"runtime"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"seif/internal/i18n"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")

	procOpenClipboard              = user32.NewProc("OpenClipboard")
	procCloseClipboard             = user32.NewProc("CloseClipboard")
	procEmptyClipboard             = user32.NewProc("EmptyClipboard")
	procSetClipboardData           = user32.NewProc("SetClipboardData")
	procGetClipboardSequenceNumber = user32.NewProc("GetClipboardSequenceNumber")
	procRegisterClipboardFormatW   = user32.NewProc("RegisterClipboardFormatW")

	procGlobalAlloc  = kernel32.NewProc("GlobalAlloc")
	procGlobalFree   = kernel32.NewProc("GlobalFree")
	procGlobalLock   = kernel32.NewProc("GlobalLock")
	procGlobalUnlock = kernel32.NewProc("GlobalUnlock")
)

const (
	cfUnicodeText = 13
	gmemMoveable  = 0x0002
)

// Set кладёт текст в буфер обмена. Текст помечается так, чтобы Windows
// не сохраняла его в журнале буфера (Win+V) и не отправляла в облачный буфер.
func Set(text string) (Token, error) {
	u16, err := windows.UTF16FromString(text)
	if err != nil {
		return Token{}, err
	}
	defer clear(u16)

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if err := open(); err != nil {
		return Token{}, err
	}
	err = func() error {
		defer procCloseClipboard.Call()
		if r, _, e := procEmptyClipboard.Call(); r == 0 {
			return i18n.Error("clipboard.error.clear", e)
		}
		data := unsafe.Slice((*byte)(unsafe.Pointer(&u16[0])), len(u16)*2)
		if err := setData(cfUnicodeText, data); err != nil {
			return err
		}
		// Метки для журнала буфера обмена и облачного буфера Windows 10/11.
		// Если их не удалось поставить, сам пароль всё равно в буфере.
		zero := []byte{0, 0, 0, 0}
		for _, name := range []string{
			"ExcludeClipboardContentFromMonitorProcessing",
			"CanIncludeInClipboardHistory",
			"CanUploadToCloudClipboard",
		} {
			if f := registerFormat(name); f != 0 {
				_ = setData(f, zero)
			}
		}
		return nil
	}()
	if err != nil {
		return Token{}, err
	}
	seq, _, _ := procGetClipboardSequenceNumber.Call()
	return Token{seq: uint32(seq), set: true}, nil // #nosec G115 -- номер в Windows 32-битный (DWORD)
}

// ClearIf очищает буфер, если в нём всё ещё то, что положил Set.
func ClearIf(t Token) error {
	if !t.set {
		return nil
	}
	if seq, _, _ := procGetClipboardSequenceNumber.Call(); uint32(seq) != t.seq { // #nosec G115 -- номер в Windows 32-битный (DWORD)
		return nil // пользователь уже скопировал что-то другое
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := open(); err != nil {
		return err
	}
	defer procCloseClipboard.Call()
	if r, _, e := procEmptyClipboard.Call(); r == 0 {
		return i18n.Error("clipboard.error.clear", e)
	}
	return nil
}

// open открывает буфер, повторяя попытки: другая программа может держать его занятым.
func open() error {
	for range 25 {
		if r, _, _ := procOpenClipboard.Call(0); r != 0 {
			return nil
		}
		time.Sleep(20 * time.Millisecond)
	}
	return i18n.Error("clipboard.error.busy")
}

func registerFormat(name string) uintptr {
	p, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return 0
	}
	r, _, _ := procRegisterClipboardFormatW.Call(uintptr(unsafe.Pointer(p)))
	return r
}

// setData копирует данные в глобальную память и отдаёт её буферу обмена.
func setData(format uintptr, data []byte) error {
	h, _, e := procGlobalAlloc.Call(gmemMoveable, uintptr(len(data)))
	if h == 0 {
		return fmt.Errorf("GlobalAlloc: %w", e)
	}
	p, _, e := procGlobalLock.Call(h)
	if p == 0 {
		procGlobalFree.Call(h)
		return fmt.Errorf("GlobalLock: %w", e)
	}
	dst := unsafe.Slice((*byte)(*(*unsafe.Pointer)(unsafe.Pointer(&p))), len(data))
	copy(dst, data)
	procGlobalUnlock.Call(h)
	if r, _, e := procSetClipboardData.Call(format, h); r == 0 {
		procGlobalFree.Call(h)
		return fmt.Errorf("SetClipboardData: %w", e)
	}
	return nil // после успешного SetClipboardData памятью владеет система
}
