//go:build windows

package coninput

import (
	"testing"
	"time"
	"unsafe"

	tea "github.com/charmbracelet/bubbletea"
	"golang.org/x/sys/windows"
)

var procWriteConsoleInputW = windows.NewLazySystemDLL("kernel32.dll").NewProc("WriteConsoleInputW")

// Тест пишет события клавиатуры в собственную консоль и проверяет,
// что Reader превращает их в нужные сообщения.
func TestReaderOwnConsole(t *testing.T) {
	r, err := Open()
	if err != nil {
		t.Skip("нет консоли:", err)
	}
	defer r.Close()
	windows.FlushConsoleInputBuffer(r.h)

	got := make(chan tea.KeyMsg, 16)
	r.Start(func(m tea.Msg) {
		if k, ok := m.(tea.KeyMsg); ok {
			got <- k
		}
	})

	key := func(vk, char uint16, state uint32) inputRecord {
		rec := inputRecord{eventType: keyEvent}
		d := rec.data[:]
		*(*int32)(unsafe.Pointer(&d[0])) = 1
		*(*uint16)(unsafe.Pointer(&d[4])) = 1
		*(*uint16)(unsafe.Pointer(&d[6])) = vk
		*(*uint16)(unsafe.Pointer(&d[10])) = char
		*(*uint32)(unsafe.Pointer(&d[12])) = state
		return rec
	}
	events := []inputRecord{
		key(0x11, 0, leftCtrl), // одиночный Ctrl
		key('B', 0, leftCtrl),  // Ctrl+B в русской раскладке
		key('B', 'и', 0),       // буква «и»
		key(0x0D, '\r', 0),     // Enter
	}
	var n uint32
	if ok, _, e := procWriteConsoleInputW.Call(uintptr(r.h), uintptr(unsafe.Pointer(&events[0])), uintptr(len(events)), uintptr(unsafe.Pointer(&n))); ok == 0 {
		t.Fatal(e)
	}

	want := []string{"ctrl+b", "и", "enter"}
	for i, w := range want {
		select {
		case k := <-got:
			if k.String() != w {
				t.Fatalf("сообщение %d: %q, ожидали %q", i, k.String(), w)
			}
		case <-time.After(3 * time.Second):
			t.Fatalf("не дождались %q", w)
		}
	}
	select {
	case k := <-got:
		t.Fatalf("лишнее сообщение %q (одиночный Ctrl не должен ничего давать)", k.String())
	case <-time.After(300 * time.Millisecond):
	}
}
