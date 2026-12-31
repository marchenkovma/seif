package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"seif/internal/vault"
)

const testMaster = "ветер кирпич луна сорок"

func openHarness(t *testing.T) *harness {
	h := newHarness(t)
	h.typeText(testMaster)
	h.key(tea.KeyEnter)
	h.typeText(testMaster)
	h.key(tea.KeyEnter)
	if h.m.scr != screenList {
		t.Fatal("база не создана")
	}
	return h
}

func TestImportScreen(t *testing.T) {
	h := openHarness(t)
	csv := filepath.Join(t.TempDir(), "мои пароли.csv")
	if err := os.WriteFile(csv, []byte("name,url,username,password,note\nпочта,https://m.by,ivanov,p1,\nбез пароля,https://n.by,u,,\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	h.key(tea.KeyCtrlP)
	if v := h.m.View(); !strings.Contains(v, "KeePassXC") || !strings.Contains(v, "Google Chrome") {
		t.Fatal(v)
	}
	h.typeText("нет такого файла")
	h.key(tea.KeyEnter)
	if h.m.imp.err == "" || h.m.scr != screenImport {
		t.Fatal("нет ошибки")
	}
	h.m.imp.input.Reset()
	h.typeText(`"` + csv + `"`)
	h.key(tea.KeyEnter)
	if v := h.m.View(); !strings.Contains(v, "Добавлено: 2") || !strings.Contains(v, "пустой пароль") {
		t.Fatalf("%s\n%s", h.m.imp.err, v)
	}
	h.key(tea.KeyEnter)
	if h.m.scr != screenList || len(h.m.view) != 2 {
		t.Fatal("нет записей в списке")
	}
	_, d, err := vault.Open(h.m.cfg.Path, []byte(testMaster))
	if err != nil || len(d.Entries) != 2 {
		t.Fatalf("на диске %+v %v", d, err)
	}
}

func TestPicksUpBrowserChanges(t *testing.T) {
	h := openHarness(t)
	s, d, err := vault.Open(h.m.cfg.Path, []byte(testMaster))
	if err != nil {
		t.Fatal(err)
	}
	put := func(e vault.Entry) {
		t.Helper()
		if n, err := s.Reload(); err != nil {
			t.Fatal(err)
		} else if n != nil {
			d = n
		}
		if i := d.Index(e.ID); i >= 0 {
			d.Entries[i] = e
		} else {
			d.Entries = append(d.Entries, e)
		}
		if err := s.Save(d); err != nil {
			t.Fatal(err)
		}
	}
	put(vault.Entry{ID: "x", Title: "из браузера", Updated: h.now})
	h.send(tickMsg(h.now))
	if len(h.m.view) != 1 {
		t.Fatal("список не обновился")
	}

	// Пока в программе открыта форма новой записи, браузер добавляет свою.
	h.key(tea.KeyCtrlA)
	h.typeText("из программы")
	put(vault.Entry{ID: "y", Title: "вторая из браузера", Updated: h.now})
	h.key(tea.KeyEnter)
	if n, _ := s.Reload(); n == nil || len(n.Entries) != 3 {
		t.Fatalf("потеряны записи: %+v", n)
	} else {
		d = n
	}

	// Ту же запись изменили в браузере.
	h.m.selectID("x")
	h.key(tea.KeyCtrlE)
	h.typeText("!")
	put(vault.Entry{ID: "x", Title: "новое", Updated: h.now.Add(time.Second)})
	h.key(tea.KeyEnter)
	if h.m.form.err == "" || h.m.data.Entries[h.m.data.Index("x")].Title != "новое" {
		t.Fatal("правка из браузера затёрта")
	}
}
