package tui

import (
	"os"
	"slices"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"seif/internal/i18n"
	"seif/internal/importer"
	"seif/internal/vault"
)

// importForm — экран импорта CSV.
type importForm struct {
	input    textinput.Model
	err      string
	result   string // не пусто — импорт выполнен
	warnings []string
}

func (m *Model) openImport() {
	ti := textinput.New()
	ti.Prompt = ""
	ti.CharLimit = 4096
	ti.Width = m.formInputWidth()
	ti.Focus()
	m.imp = importForm{input: ti}
	m.scr = screenImport
}

func (m *Model) keyImport(msg tea.KeyMsg) tea.Cmd {
	f := &m.imp
	switch key := msg.String(); {
	case key == "ctrl+l":
		m.lock(i18n.T("Заблокировано"))
		return nil
	case key == "esc", key == "enter" && f.result != "":
		m.imp = importForm{}
		m.scr = screenList
		return nil
	case key == "enter":
		m.runImport()
		return nil
	}
	if f.result != "" {
		return nil
	}
	f.err = ""
	var cmd tea.Cmd
	f.input, cmd = f.input.Update(msg)
	return cmd
}

func (m *Model) runImport() {
	f := &m.imp
	// Перетащенный в консоль файл вставляется путём в кавычках.
	path := strings.Trim(strings.TrimSpace(f.input.Value()), `"'`)
	if path == "" {
		f.err = i18n.T("Укажите файл")
		return
	}
	file, err := os.Open(path)
	if err != nil {
		f.err = i18n.T("Не удалось открыть файл: {0}", err)
		return
	}
	res, err := importer.ParseCSV(file)
	file.Close()
	if err != nil {
		f.err = err.Error()
		return
	}
	if !m.sync() {
		return
	}
	next := &vault.Data{Entries: slices.Clone(m.data.Entries)}
	added, dup, warnings := importer.Merge(next, res.Entries)
	if added > 0 {
		if err := m.store.Save(next); err != nil {
			f.err = i18n.T("Не удалось сохранить базу: {0}", err)
			return
		}
		m.data = next
		m.refresh()
	}
	f.warnings = append(res.Warnings, warnings...)
	f.result = i18n.T("Добавлено: {0}, пропущено повторов: {1}", added, dup)
	m.setStatus(i18n.T("Теперь удалите CSV: пароли в нём не зашифрованы"), kindWarn, 15*time.Second)
}

func (m *Model) viewImport() string {
	f := &m.imp
	keys := []keyHint{{"Enter", i18n.T("Импортировать")}, {"Esc", i18n.T("Отмена")}}
	if f.result != "" {
		keys = []keyHint{{"Enter", i18n.T("К списку")}}
	}
	foot := keysBar(keys, m.w)
	rows := max(1, m.h-2-len(foot)-2)
	w := max(1, m.w-4)

	lines := []string{sBrand.Render(i18n.T("Импорт паролей")), ""}
	if f.result == "" {
		lines = append(lines, sHi.Render(padRight(i18n.T("Файл CSV"), labelWidth(12, i18n.T("Файл CSV"))))+f.input.View(), "",
			sDim.Render(i18n.T("Введите путь или перетащите файл в это окно.")), "",
			sFg.Render("Google Chrome"),
			sDim.Render("  "+i18n.T("chrome://password-manager/settings → «Экспорт паролей» → «Скачать файл»")), "",
			sFg.Render("KeePassXC"),
			sDim.Render("  "+i18n.T("меню «База данных» → «Экспорт» → «Файл CSV»")), "",
			sDim.Render(i18n.T("Записи с тем же названием, логином и адресом пропускаются.")))
	} else {
		lines = append(lines, sAcc.Render(f.result), "")
		// Последняя строка нужна для числа не поместившихся предупреждений.
		room := max(0, rows-len(lines)-1)
		for _, t := range f.warnings[:min(room, len(f.warnings))] {
			lines = append(lines, sWarn.Render(t))
		}
		if n := len(f.warnings) - room; n > 0 {
			lines = append(lines, sDim.Render(i18n.T("и ещё предупреждений: {0}", n)))
		}
	}
	for i := range lines {
		lines[i] = ansi.Truncate(lines[i], w, "…")
	}
	box := sBox.Width(m.w - 2).Render(fitLines(lines, rows))

	status := m.statusLine()
	if f.err != "" {
		status = ansi.Truncate(sErr.Render(f.err), m.w, "…")
	}
	return strings.Join([]string{m.header(), box, status, strings.Join(foot, "\n")}, "\n")
}
