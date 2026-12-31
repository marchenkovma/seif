//go:build windows

package clip

import (
	"runtime"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	procGetClipboardData           = user32.NewProc("GetClipboardData")
	procIsClipboardFormatAvailable = user32.NewProc("IsClipboardFormatAvailable")
)

// readText читает текст из буфера обмена; ok=false, если текста нет.
func readText(t *testing.T) (string, bool) {
	t.Helper()
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := open(); err != nil {
		t.Fatal(err)
	}
	defer procCloseClipboard.Call()
	h, _, _ := procGetClipboardData.Call(cfUnicodeText)
	if h == 0 {
		return "", false
	}
	p, _, _ := procGlobalLock.Call(h)
	if p == 0 {
		return "", false
	}
	defer procGlobalUnlock.Call(h)
	return windows.UTF16PtrToString((*uint16)(*(*unsafe.Pointer)(unsafe.Pointer(&p)))), true
}

func formatAvailable(t *testing.T, name string) bool {
	t.Helper()
	f := registerFormat(name)
	r, _, _ := procIsClipboardFormatAvailable.Call(f)
	return r != 0
}

func TestSetAndClear(t *testing.T) {
	// Тест работает с настоящим буфером обмена: сохраняем текст пользователя и возвращаем его.
	saved, hadText := readText(t)
	t.Cleanup(func() {
		if hadText {
			Set(saved)
		}
	})

	tok, err := Set("Пароль-для-теста ✓ 𝄞")
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := readText(t); got != "Пароль-для-теста ✓ 𝄞" {
		t.Fatalf("в буфере %q", got)
	}
	for _, f := range []string{"ExcludeClipboardContentFromMonitorProcessing", "CanIncludeInClipboardHistory", "CanUploadToCloudClipboard"} {
		if !formatAvailable(t, f) {
			t.Errorf("нет метки %s", f)
		}
	}

	if err := ClearIf(tok); err != nil {
		t.Fatal(err)
	}
	if got, ok := readText(t); ok && got != "" {
		t.Fatalf("буфер не очищен: %q", got)
	}
}

func TestClearIfKeepsNewerContent(t *testing.T) {
	saved, hadText := readText(t)
	t.Cleanup(func() {
		if hadText {
			Set(saved)
		}
	})

	old, err := Set("старый пароль")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Set("пользователь скопировал другое"); err != nil {
		t.Fatal(err)
	}
	if err := ClearIf(old); err != nil {
		t.Fatal(err)
	}
	if got, _ := readText(t); got != "пользователь скопировал другое" {
		t.Fatalf("ClearIf стёр чужое содержимое, в буфере %q", got)
	}
}
