package tui

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"seif/internal/vault"
)

func init() {
	vault.DefaultKDF = vault.KDFParams{Time: 1, MemoryKiB: 8 * 1024, Threads: 1}
}

type harness struct {
	t   *testing.T
	m   *Model
	now time.Time
}

func newHarness(t *testing.T) *harness {
	h := &harness{t: t, now: time.Date(2026, 11, 26, 10, 0, 0, 0, time.Local)}
	h.m = New(Config{Path: filepath.Join(t.TempDir(), "test.seif"), LockAfter: 5 * time.Minute, ClipFor: 20 * time.Second})
	h.m.now = func() time.Time { return h.now }
	h.m.lastKey = h.now
	h.m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	t.Cleanup(h.m.Shutdown)
	return h
}

// send передаёт сообщение и выполняет команды, которые не являются таймерами.
func (h *harness) send(msg tea.Msg) {
	_, cmd := h.m.Update(msg)
	if h.m.busy && cmd != nil {
		h.send(cmd()) // открытие базы: ждём результат Argon2id
		return
	}
	h.run(cmd)
}

func (h *harness) run(cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	done := make(chan tea.Msg, 1)
	go func() { done <- cmd() }()
	select {
	case msg := <-done:
		switch msg := msg.(type) {
		case openedMsg:
			h.send(msg)
		case tea.BatchMsg:
			for _, c := range msg {
				h.run(c)
			}
		}
	case <-time.After(50 * time.Millisecond):
		// таймеры и мигание курсора не ждём
	}
}

func (h *harness) typeText(s string) {
	h.send(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)})
}

func (h *harness) key(t tea.KeyType) { h.send(tea.KeyMsg{Type: t}) }

func TestFullFlow(t *testing.T) {
	h := newHarness(t)
	m := h.m
	if !m.creating || m.scr != screenLock {
		t.Fatal("для несуществующего файла ожидали экран создания базы")
	}

	// Слишком короткий мастер-пароль.
	h.typeText("короткий")
	h.key(tea.KeyEnter)
	if m.lockKind != kindErr || !strings.Contains(m.lockMsg, "не меньше") {
		t.Fatalf("короткий пароль принят: %q", m.lockMsg)
	}

	// Нормальный пароль, но повтор не совпадает.
	m.pw.Reset()
	h.typeText("ветер кирпич луна сорок")
	h.key(tea.KeyEnter)
	h.typeText("ветер кирпич луна сорок!")
	h.key(tea.KeyEnter)
	if m.scr != screenLock || !strings.Contains(m.lockMsg, "не совпадают") {
		t.Fatalf("несовпадающие пароли приняты: %q", m.lockMsg)
	}

	h.typeText("ветер кирпич луна сорок")
	h.key(tea.KeyEnter)
	if m.scr != screenList || m.store == nil {
		t.Fatalf("база не создана, экран %v, сообщение %q", m.scr, m.lockMsg)
	}

	// Добавляем две записи.
	add := func(title, user, pass, folder string) {
		h.send(tea.KeyMsg{Type: tea.KeyCtrlA})
		if m.scr != screenForm {
			t.Fatal("Ctrl+A не открыл форму")
		}
		h.typeText(title)
		h.key(tea.KeyTab)
		h.typeText(user)
		h.key(tea.KeyTab)
		if pass == "" {
			h.send(tea.KeyMsg{Type: tea.KeyCtrlG})
		} else {
			h.typeText(pass)
		}
		h.key(tea.KeyTab)
		h.key(tea.KeyTab)
		h.typeText(folder)
		h.key(tea.KeyEnter)
		if m.scr != screenList {
			t.Fatalf("форма не закрылась: %q", m.form.err)
		}
	}
	add("srv-db01", "postgres", "Bm3$Lw7@Qe5", "Серверы")
	add("Jira", "m.ivanov", "", "Веб")

	if len(m.data.Entries) != 2 {
		t.Fatalf("ожидали 2 записи, есть %d", len(m.data.Entries))
	}
	if p := m.data.Entries[1].Password; len(p) != 20 {
		t.Fatalf("Ctrl+G должен был сгенерировать пароль из 20 символов, получили %q", p)
	}
	if got := m.current().Title; got != "Jira" {
		t.Fatalf("после сохранения курсор должен стоять на новой записи, стоит на %q", got)
	}

	// Поиск.
	h.typeText("серв")
	if len(m.view) != 1 || m.current().Title != "srv-db01" {
		t.Fatalf("поиск «серв» нашёл %d записей", len(m.view))
	}
	if !strings.Contains(m.View(), "srv-db01") {
		t.Fatal("найденной записи нет на экране")
	}
	h.key(tea.KeyEsc)
	if len(m.view) != 2 {
		t.Fatal("Esc не сбросил поиск")
	}

	// Пароль не виден, пока не нажали Ctrl+O.
	if strings.Contains(m.View(), m.current().Password) {
		t.Fatal("пароль показан без Ctrl+O")
	}
	h.send(tea.KeyMsg{Type: tea.KeyCtrlO})
	if !strings.Contains(m.View(), m.current().Password) {
		t.Fatal("Ctrl+O не показал пароль")
	}

	// Удаление с отменой и с подтверждением.
	h.send(tea.KeyMsg{Type: tea.KeyCtrlD})
	h.typeText("н")
	if len(m.data.Entries) != 2 {
		t.Fatal("запись удалена без подтверждения")
	}
	h.send(tea.KeyMsg{Type: tea.KeyCtrlD})
	h.typeText("д")
	if len(m.data.Entries) != 1 {
		t.Fatal("запись не удалилась после «д»")
	}

	// Блокировка и повторное открытие.
	h.send(tea.KeyMsg{Type: tea.KeyCtrlL})
	if m.scr != screenLock || m.store != nil || m.data != nil {
		t.Fatal("Ctrl+L не заблокировал базу")
	}
	if m.creating {
		t.Fatal("после блокировки снова предлагается создать базу")
	}
	h.typeText("неверный пароль")
	h.key(tea.KeyEnter)
	if m.scr != screenLock || m.lockKind != kindErr {
		t.Fatal("база открылась с неверным паролем")
	}
	h.typeText("ветер кирпич луна сорок")
	h.key(tea.KeyEnter)
	if m.scr != screenList || len(m.data.Entries) != 1 {
		t.Fatal("база не открылась с верным паролем или потеряла записи")
	}

	// Автоблокировка по таймеру.
	h.now = h.now.Add(4 * time.Minute)
	h.send(tickMsg(h.now))
	if m.scr != screenList {
		t.Fatal("заблокировалось раньше времени")
	}
	h.now = h.now.Add(time.Minute + time.Second)
	h.send(tickMsg(h.now))
	if m.scr != screenLock || m.store != nil {
		t.Fatal("автоблокировка не сработала")
	}
}

func TestSmallTerminalDoesNotPanic(t *testing.T) {
	h := newHarness(t)
	for _, size := range [][2]int{{40, 12}, {80, 24}, {20, 6}} {
		h.send(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		_ = h.m.View()
	}
}

// openWithEntries создаёт базу с записями и открывает её в интерфейсе.
func openWithEntries(t *testing.T, entries ...vault.Entry) *harness {
	h := newHarness(t)
	s, d, err := vault.Create(h.m.cfg.Path, []byte("ветер кирпич луна сорок"), vault.DefaultKDF)
	if err != nil {
		t.Fatal(err)
	}
	d.Entries = append(d.Entries, entries...)
	if err := s.Save(d); err != nil {
		t.Fatal(err)
	}
	s.Close()
	h.m.resetLock("")
	h.typeText("ветер кирпич луна сорок")
	h.key(tea.KeyEnter)
	if h.m.scr != screenList {
		t.Fatalf("база не открылась: %q", h.m.lockMsg)
	}
	return h
}

// Ошибка из первой версии: одиночный Ctrl в Windows приходит как символ с кодом 0,
// он попадал в поиск, и после этого ни одно сочетание с Ctrl не находило запись.
func TestBareCtrlDoesNotBreakSearch(t *testing.T) {
	h := openWithEntries(t, vault.Entry{ID: vault.NewID(), Title: "Jira", Password: "p"})
	h.send(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{0}}) // одиночный Ctrl
	if h.m.query != "" || len(h.m.view) != 1 {
		t.Fatalf("одиночный Ctrl изменил поиск: %q", h.m.query)
	}
	h.send(tea.KeyMsg{Type: tea.KeyCtrlE})
	if h.m.scr != screenForm {
		t.Fatal("Ctrl+E после одиночного Ctrl не открыл запись")
	}
	h.send(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{0}}) // Ctrl в форме
	h.key(tea.KeyEnter)
	if got := h.m.data.Entries[0].Title; got != "Jira" {
		t.Fatalf("в название попал невидимый символ: %q", got)
	}
}

func TestOldNulCharsCleanedOnOpen(t *testing.T) {
	h := openWithEntries(t, vault.Entry{ID: vault.NewID(), Title: "Ji\x00ra", Username: "\x00m.ivanov", Notes: "строка 1\nстрока 2"})
	e := h.m.data.Entries[0]
	if e.Title != "Jira" || e.Username != "m.ivanov" {
		t.Fatalf("невидимые символы не убраны: %q %q", e.Title, e.Username)
	}
	if e.Notes != "строка 1\nстрока 2" {
		t.Fatalf("переносы строк в заметках потерялись: %q", e.Notes)
	}
	_, d, err := vault.Open(h.m.cfg.Path, []byte("ветер кирпич луна сорок"))
	if err != nil || d.Entries[0].Title != "Jira" {
		t.Fatal("исправленная запись не сохранилась в файл")
	}
}
