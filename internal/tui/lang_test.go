package tui

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"seif/internal/i18n"
)

// На любом языке экран занимает ровно своё место, а русских слов на нём нет.
func TestScreensInEveryLanguage(t *testing.T) {
	defer i18n.Use(i18n.Source)
	russian := regexp.MustCompile(`[а-яёА-ЯЁ]`)
	for _, l := range i18n.Languages {
		i18n.Use(l.Code)
		m := New(Config{Path: filepath.Join(t.TempDir(), "notes.dat"), LockAfter: 1e12, ClipFor: 1e10})
		m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
		check := func(name, view string) {
			if got := strings.Count(view, "\n") + 1; got > 24 {
				t.Errorf("%s, %s: строк %d", l.Code, name, got)
			}
			for _, line := range strings.Split(view, "\n") {
				if w := ansi.StringWidth(line); w > 80 {
					t.Errorf("%s, %s: ширина %d: %q", l.Code, name, w, ansi.Strip(line))
				}
			}
			if l.Code != "ru" && l.Code != "uk" && russian.MatchString(view) {
				t.Errorf("%s, %s: остались русские слова", l.Code, name)
			}
		}
		check("блокировка", m.View())
		m.scr = screenList
		check("список", m.View())
		m.openForm(nil)
		check("форма", m.View())
		m.openImport()
		check("импорт", m.View())
	}
}
