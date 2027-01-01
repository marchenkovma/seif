package tui

import (
	"os"
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"seif/internal/i18n"
)

// Выгружает экраны консоли для картинок в README, см. tests/demo:
//
//	SEIF_TUI=папка SEIF_TUI_CSV=файл SEIF_TUI_LANG=en go test -run TestShots ./internal/tui
func TestShots(t *testing.T) {
	dir := os.Getenv("SEIF_TUI")
	if dir == "" {
		t.Skip("только для картинок")
	}
	i18n.Use(os.Getenv("SEIF_TUI_LANG"))
	lipgloss.SetColorProfile(termenv.TrueColor)
	lipgloss.SetHasDarkBackground(true)
	h := newHarness(t)
	h.m.cfg.Path = filepath.Join(t.TempDir(), "notes.dat")
	h.m.Update(tea.WindowSizeMsg{Width: 118, Height: 23})
	for range 2 {
		h.typeText("console demo pass")
		h.key(tea.KeyEnter)
	}
	h.key(tea.KeyCtrlP)
	h.typeText(os.Getenv("SEIF_TUI_CSV"))
	h.key(tea.KeyEnter) // импорт
	h.key(tea.KeyEnter) // к списку
	h.m.status = ""
	if len(h.m.data.Entries) < 5 {
		t.Fatalf("записи не загрузились: %s", h.m.View())
	}
	save := func(name string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(h.m.View()), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	save("list.ansi")
	h.key(tea.KeyF1)
	save("keys.ansi")
}
