package coninput

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestTranslate(t *testing.T) {
	tests := []struct {
		name string
		ev   Event
		want string // tea.KeyMsg.String(); пусто — сообщения нет
	}{
		{"одиночный Ctrl", Event{Down: true, VK: 0x11, State: leftCtrl}, ""},
		{"одиночный Alt", Event{Down: true, VK: 0x12, State: leftAlt}, ""},
		{"CapsLock", Event{Down: true, VK: 0x14}, ""},
		{"отпускание клавиши", Event{Down: false, VK: 'B', Char: 'b'}, ""},
		{"Ctrl+B, английская раскладка", Event{Down: true, VK: 'B', Char: 2, State: leftCtrl}, "ctrl+b"},
		{"Ctrl+B, русская раскладка", Event{Down: true, VK: 'B', Char: 0, State: leftCtrl}, "ctrl+b"},
		{"правый Ctrl+Q", Event{Down: true, VK: 'Q', State: rightCtrl}, "ctrl+q"},
		{"русская буква", Event{Down: true, VK: 'B', Char: 'и'}, "и"},
		{"заглавная", Event{Down: true, VK: 'B', Char: 'И', State: shift}, "И"},
		{"AltGr — это символ, не Ctrl", Event{Down: true, VK: 'E', Char: '€', State: leftCtrl | rightAlt}, "€"},
		{"пробел", Event{Down: true, VK: 0x20, Char: ' '}, " "},
		{"Enter", Event{Down: true, VK: 0x0D, Char: '\r'}, "enter"},
		{"Shift+Tab", Event{Down: true, VK: 0x09, State: shift}, "shift+tab"},
		{"Esc", Event{Down: true, VK: 0x1B, Char: 0x1B}, "esc"},
		{"Backspace", Event{Down: true, VK: 0x08, Char: 8}, "backspace"},
		{"стрелка вниз", Event{Down: true, VK: 0x28}, "down"},
		{"вставка символа без кода клавиши", Event{Down: true, VK: 0, Char: 'ё'}, "ё"},
	}
	for _, tt := range tests {
		var tr Translator
		msgs := tr.Translate(tt.ev)
		got := ""
		if len(msgs) > 0 {
			got = msgs[0].String()
		}
		if got != tt.want {
			t.Errorf("%s: получили %q, ожидали %q", tt.name, got, tt.want)
		}
	}
}

func TestRepeatAndSurrogates(t *testing.T) {
	var tr Translator
	if n := len(tr.Translate(Event{Down: true, VK: 0x28, Repeat: 3})); n != 3 {
		t.Fatalf("повтор 3 дал %d сообщений", n)
	}
	// 😀 = D83D DE00
	if m := tr.Translate(Event{Down: true, Char: 0xD83D}); m != nil {
		t.Fatal("первая половина суррогатной пары не должна давать символ")
	}
	m := tr.Translate(Event{Down: true, Char: 0xDE00})
	if len(m) != 1 || m[0].Type != tea.KeyRunes || m[0].Runes[0] != '😀' {
		t.Fatalf("суррогатная пара собрана неверно: %v", m)
	}
}
