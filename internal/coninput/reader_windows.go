//go:build windows

package coninput

import (
	"encoding/binary"
	"errors"
	"os"
	"sync"
	"unsafe"

	tea "github.com/charmbracelet/bubbletea"
	"golang.org/x/sys/windows"
)

var procReadConsoleInputW = windows.NewLazySystemDLL("kernel32.dll").NewProc("ReadConsoleInputW")

const (
	keyEvent        = 0x0001
	bufferSizeEvent = 0x0004
)

// inputRecord — INPUT_RECORD: тип события и 16 байт данных.
type inputRecord struct {
	eventType uint16
	_         uint16
	data      [16]byte
}

// Reader читает события своей консоли.
type Reader struct {
	f        *os.File
	h        windows.Handle
	origMode uint32
	quit     chan struct{}
	done     chan struct{}
	once     sync.Once
}

// Open подключается к консоли и включает «сырой» режим ввода.
// Если программа запущена не в консоли, возвращает ошибку.
func Open() (*Reader, error) {
	f, err := os.OpenFile("CONIN$", os.O_RDWR, 0)
	if err != nil {
		return nil, err
	}
	h := windows.Handle(f.Fd())
	var mode uint32
	if err := windows.GetConsoleMode(h, &mode); err != nil {
		f.Close()
		return nil, errors.New("not a console")
	}
	// Без построчного ввода, эха и обработки Ctrl+C системой; сохраняем
	// выделение мышью (QuickEdit), если пользователь его включил.
	raw := uint32(windows.ENABLE_WINDOW_INPUT|windows.ENABLE_EXTENDED_FLAGS) | mode&windows.ENABLE_QUICK_EDIT_MODE
	if err := windows.SetConsoleMode(h, raw); err != nil {
		f.Close()
		return nil, err
	}
	return &Reader{f: f, h: h, origMode: mode, quit: make(chan struct{}), done: make(chan struct{})}, nil
}

// Start читает события в отдельной горутине и передаёт их в send.
func (r *Reader) Start(send func(tea.Msg)) {
	go func() {
		defer close(r.done)
		var tr Translator
		lastW, lastH := 0, 0
		sendSize := func() {
			if w, h, ok := windowSize(); ok && (w != lastW || h != lastH) {
				lastW, lastH = w, h
				send(tea.WindowSizeMsg{Width: w, Height: h})
			}
		}
		buf := make([]inputRecord, 32)
		for {
			select {
			case <-r.quit:
				return
			default:
			}
			// Ждём ввод не дольше 200 мс, чтобы заодно заметить изменение
			// размера окна и вовремя остановиться.
			ev, err := windows.WaitForSingleObject(r.h, 200)
			if err != nil {
				return
			}
			if ev == uint32(windows.WAIT_TIMEOUT) {
				sendSize()
				continue
			}
			var n uint32
			ok, _, _ := procReadConsoleInputW.Call(uintptr(r.h), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), uintptr(unsafe.Pointer(&n)))
			if ok == 0 {
				return
			}
			for _, rec := range buf[:n] {
				switch rec.eventType {
				case keyEvent:
					d := rec.data[:]
					e := Event{
						Down:   binary.LittleEndian.Uint32(d[0:]) != 0,
						Repeat: binary.LittleEndian.Uint16(d[4:]),
						VK:     binary.LittleEndian.Uint16(d[6:]),
						Char:   binary.LittleEndian.Uint16(d[10:]),
						State:  binary.LittleEndian.Uint32(d[12:]),
					}
					for _, k := range tr.Translate(e) {
						send(k)
					}
				case bufferSizeEvent:
					sendSize()
				}
			}
			clear(buf)
		}
	}()
}

// Close останавливает чтение и возвращает консоли прежний режим.
func (r *Reader) Close() {
	r.once.Do(func() {
		close(r.quit)
		<-r.done
		windows.SetConsoleMode(r.h, r.origMode)
		r.f.Close()
	})
}

func windowSize() (w, h int, ok bool) {
	var info windows.ConsoleScreenBufferInfo
	if err := windows.GetConsoleScreenBufferInfo(windows.Stdout, &info); err != nil {
		return 0, 0, false
	}
	return int(info.Window.Right-info.Window.Left) + 1, int(info.Window.Bottom-info.Window.Top) + 1, true
}
