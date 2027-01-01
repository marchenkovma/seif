// Package coninput читает клавиатуру собственной консоли Windows
// (ReadConsoleInput) и передаёт нажатия в Bubble Tea.
//
// Зачем свой ввод: стандартный ввод Bubble Tea в Windows передаёт одиночный
// Ctrl как символ с кодом 0, а сочетание Ctrl+буква определяет по символу,
// которого в русской раскладке нет. Здесь Ctrl+буква определяется по коду
// клавиши из события, а нажатия одних модификаторов пропускаются.
// Читается только ввод своего окна — состояние клавиатуры системы не
// опрашивается.
package coninput

import (
	"unicode/utf16"

	tea "github.com/charmbracelet/bubbletea"
)

// Event — нажатие клавиши (поля KEY_EVENT_RECORD).
type Event struct {
	Down   bool
	Repeat uint16
	VK     uint16 // код клавиши Windows
	Char   uint16 // символ UTF-16, 0 — нет символа
	State  uint32 // dwControlKeyState
}

// Флаги dwControlKeyState.
const (
	rightAlt  = 0x0001
	leftAlt   = 0x0002
	rightCtrl = 0x0004
	leftCtrl  = 0x0008
	shift     = 0x0010
)

// Translator переводит события клавиатуры в сообщения Bubble Tea.
// Хранит первую половину суррогатной пары UTF-16.
type Translator struct{ high uint16 }

// Translate возвращает сообщения для одного события (с учётом повторов).
func (t *Translator) Translate(e Event) []tea.KeyMsg {
	if !e.Down {
		return nil
	}
	k, ok := t.one(e)
	if !ok {
		return nil
	}
	out := make([]tea.KeyMsg, max(1, int(e.Repeat)))
	for i := range out {
		out[i] = k
	}
	return out
}

var special = map[uint16]tea.KeyType{
	0x0D: tea.KeyEnter,
	0x08: tea.KeyBackspace,
	0x1B: tea.KeyEsc,
	0x26: tea.KeyUp,
	0x28: tea.KeyDown,
	0x25: tea.KeyLeft,
	0x27: tea.KeyRight,
	0x24: tea.KeyHome,
	0x23: tea.KeyEnd,
	0x21: tea.KeyPgUp,
	0x22: tea.KeyPgDown,
	0x2E: tea.KeyDelete,
	0x70: tea.KeyF1,
}

// Клавиши-модификаторы и переключатели: сами по себе ничего не вводят.
var modifiers = map[uint16]bool{
	0x10: true, 0x11: true, 0x12: true, // Shift, Ctrl, Alt
	0x5B: true, 0x5C: true, 0x5D: true, // Win, Win, меню
	0x14: true, 0x90: true, 0x91: true, // CapsLock, NumLock, ScrollLock
	0xA0: true, 0xA1: true, 0xA2: true, 0xA3: true, 0xA4: true, 0xA5: true,
}

func (t *Translator) one(e Event) (tea.KeyMsg, bool) {
	if modifiers[e.VK] {
		return tea.KeyMsg{}, false
	}
	ctrl := e.State&(leftCtrl|rightCtrl) != 0
	alt := e.State&(leftAlt|rightAlt) != 0
	altGr := e.State&rightAlt != 0 && e.State&leftCtrl != 0 // так Windows сообщает AltGr

	if e.VK == 0x09 {
		if e.State&shift != 0 {
			return tea.KeyMsg{Type: tea.KeyShiftTab}, true
		}
		return tea.KeyMsg{Type: tea.KeyTab}, true
	}
	if k, ok := special[e.VK]; ok {
		return tea.KeyMsg{Type: k}, true
	}
	// Ctrl+буква — по коду клавиши, в любой раскладке.
	if ctrl && !altGr && e.VK >= 'A' && e.VK <= 'Z' {
		return tea.KeyMsg{Type: tea.KeyCtrlA + tea.KeyType(e.VK-'A')}, true
	}

	c := e.Char
	if c < 0x20 || c == 0x7F {
		return tea.KeyMsg{}, false
	}
	var r rune
	switch {
	case utf16.IsSurrogate(rune(c)) && c < 0xDC00: // первая половина пары
		t.high = c
		return tea.KeyMsg{}, false
	case utf16.IsSurrogate(rune(c)):
		if t.high == 0 {
			return tea.KeyMsg{}, false
		}
		r = utf16.DecodeRune(rune(t.high), rune(c))
		t.high = 0
	default:
		t.high = 0
		r = rune(c)
	}
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}, Alt: alt && !altGr && !ctrl}, true
}
