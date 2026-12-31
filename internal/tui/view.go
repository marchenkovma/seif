package tui

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"seif/internal/gen"
	"seif/internal/i18n"
	"seif/internal/vault"
)

type keyHint struct{ key, label string }

// View рисует текущий экран.
func (m *Model) View() string {
	if m.w == 0 || m.h == 0 {
		return ""
	}
	switch m.scr {
	case screenLock:
		return m.viewLock()
	case screenForm:
		return m.viewForm()
	case screenImport:
		return m.viewImport()
	}
	return m.viewList()
}

// ---------- экран блокировки ----------

func (m *Model) viewLock() string {
	lines := []string{sBrand.Render(i18n.T("С Е Й Ф")), ""}
	if m.creating {
		lines = append(lines, sFg.Render(i18n.T("Новая база")), sDim.Render(ansi.Truncate(m.cfg.Path, 48, "…")))
	} else {
		lines = append(lines, sDim.Render(fileInfo(m.cfg.Path)))
	}
	lw := labelWidth(15, i18n.T("Мастер-пароль"), i18n.T("Ещё раз"))
	lines = append(lines, "", sDim.Render(padRight(i18n.T("Мастер-пароль"), lw))+m.pw.View())
	if m.creating {
		lines = append(lines, sDim.Render(padRight(i18n.T("Ещё раз"), lw))+m.pw2.View())
	}
	msg, kind := m.lockMsg, m.lockKind
	if msg == "" && m.creating {
		msg = i18n.T("Не меньше {0} символов. Забытый мастер-пароль восстановить нельзя.", vault.MinMasterLen)
	}
	lines = append(lines, "", kindStyle(kind).Width(46).Render(msg))
	box := sBox.Padding(1, 3).Render(strings.Join(lines, "\n"))

	keys := []keyHint{{"Enter", i18n.T("Открыть")}}
	if m.creating {
		keys = []keyHint{{"Tab", i18n.T("Другое поле")}, {"Enter", i18n.T("Создать базу")}}
	}
	keys = append(keys, keyHint{"Ctrl+Q", i18n.T("Выход")})
	foot := keysBar(keys, m.w)
	area := lipgloss.Place(m.w, max(1, m.h-len(foot)), lipgloss.Center, lipgloss.Center, box)
	return area + "\n" + strings.Join(foot, "\n")
}

func fileInfo(path string) string {
	st, err := os.Stat(path)
	if err != nil {
		return filepath.Base(path)
	}
	return i18n.T("{0} · {1} · изменён {2}", filepath.Base(path), humanSize(st.Size()), formatTime(st.ModTime()))
}

func humanSize(n int64) string {
	switch {
	case n < 1024:
		return i18n.T("{0} Б", n)
	case n < 1024*1024:
		return i18n.T("{0} КБ", (n+1023)/1024)
	}
	return i18n.T("{0} МБ", fmt.Sprintf("%.1f", float64(n)/1024/1024))
}

// ---------- список ----------

func (m *Model) listKeys() []keyHint {
	show := i18n.T("Показать")
	if m.reveal {
		show = i18n.T("Скрыть")
	}
	keys := []keyHint{
		{"Enter", i18n.T("Пароль")}, {"Ctrl+B", i18n.T("Логин")}, {"Ctrl+O", show},
		{"Ctrl+A", i18n.T("Новая запись")}, {"Ctrl+E", i18n.T("Изменить")}, {"Ctrl+D", i18n.T("Удалить")},
		{"Ctrl+P", i18n.T("Импорт")}, {"Ctrl+L", i18n.T("Заблокировать")},
	}
	return append(keys, keyHint{"Ctrl+Q", i18n.T("Выход")})
}

type listLayout struct {
	foot        []string
	wide        bool
	listH, detH int
}

func (m *Model) layoutList() listLayout {
	l := listLayout{foot: keysBar(m.listKeys(), m.w), wide: m.w >= 96}
	bodyH := max(3, m.h-3-len(l.foot)) // строки заголовка, поиска и статуса
	l.listH = bodyH
	if l.wide {
		l.detH = bodyH
	} else if bodyH >= 16 {
		l.detH = 9
		l.listH = bodyH - l.detH
	}
	return l
}

// listRows — сколько записей помещается в списке (для PageUp/PageDown).
func (m *Model) listRows() int {
	return max(1, m.layoutList().listH-2)
}

func (m *Model) viewList() string {
	l := m.layoutList()
	var body string
	if l.wide {
		lw := m.w * 57 / 100
		body = lipgloss.JoinHorizontal(lipgloss.Top,
			m.renderList(lw, l.listH), " ", m.renderDetails(m.w-lw-1, l.detH))
	} else {
		body = m.renderList(m.w, l.listH)
		if l.detH > 0 {
			body = lipgloss.JoinVertical(lipgloss.Left, body, m.renderDetails(m.w, l.detH))
		}
	}
	return strings.Join([]string{m.header(), m.searchLine(), body, m.statusLine(), strings.Join(l.foot, "\n")}, "\n")
}

func (m *Model) header() string {
	n := 0
	if m.data != nil {
		n = len(m.data.Entries)
	}
	left := sBrand.Render(i18n.T("С Е Й Ф")) + "  " + sDim.Render(i18n.T("{0} · записей: {1}", filepath.Base(m.cfg.Path), n))
	right := ""
	if m.cfg.LockAfter > 0 {
		rest := max(0, m.cfg.LockAfter-m.now().Sub(m.lastKey))
		s := int(math.Ceil(rest.Seconds()))
		right = sDim.Render(i18n.T("блокировка через {0}", fmt.Sprintf("%d:%02d", s/60, s%60)))
	}
	return spread(left, right, m.w)
}

func (m *Model) searchLine() string {
	left := sAcc.Render(i18n.T("Поиск") + " › ")
	if m.query == "" {
		left += sAcc.Render("▌") + sDim.Render(" "+i18n.T("название, логин, адрес или папка"))
	} else {
		left += sHi.Render(m.query) + sAcc.Render("▌")
	}
	total := 0
	if m.data != nil {
		total = len(m.data.Entries)
	}
	return spread(left, sDim.Render(i18n.T("{0} из {1}", len(m.view), total)), m.w)
}

func (m *Model) statusLine() string {
	var s string
	switch {
	case m.confirmID != "":
		title := ""
		if i := m.data.Index(m.confirmID); i >= 0 {
			title = m.data.Entries[i].Title
		}
		s = sWarn.Render(i18n.T("Удалить «{0}»? Y или Д — да, любая другая клавиша — нет", title))
	case m.status != "":
		s = kindStyle(m.statusKind).Render(m.status)
	case m.clipTok.Valid():
		left := max(0, int(math.Ceil(m.clipUntil.Sub(m.now()).Seconds())))
		total := max(1, int(m.cfg.ClipFor.Seconds()))
		const cells = 10
		f := min(cells, cells*left/total)
		s = sAcc.Render("✓ "+i18n.T("{0} в буфере, очистка через {1} с", m.clipWhat, left)+" ") +
			sAcc.Render(strings.Repeat("█", f)) + sDim.Render(strings.Repeat("░", cells-f))
	}
	return ansi.Truncate(s, m.w, "…")
}

func (m *Model) renderList(w, h int) string {
	inner, rows := max(10, w-4), max(1, h-2)
	if m.sel < m.top {
		m.top = m.sel
	}
	if m.sel >= m.top+rows {
		m.top = m.sel - rows + 1
	}
	m.top = max(0, min(m.top, len(m.view)-rows))

	var lines []string
	switch {
	case m.data == nil || len(m.data.Entries) == 0:
		lines = []string{
			sDim.Render(i18n.T("База пуста.")),
			sDim.Render(i18n.T("Ctrl+A — добавить запись.")),
			sDim.Render(i18n.T("Ctrl+P — импорт из Chrome, KeePassXC или CSV.")),
		}
	case len(m.view) == 0:
		lines = []string{
			sDim.Render(ansi.Truncate(i18n.T("Ничего не найдено по «{0}».", m.query), inner, "…")),
			sDim.Render(i18n.T("Esc — сбросить поиск, Ctrl+A — добавить запись.")),
		}
	default:
		words := vault.Words(m.query)
		folderW := min(14, inner/5)
		userW := 0
		if inner >= 60 {
			userW = inner * 28 / 100
		}
		titleW := inner - 2 - folderW - 1
		if userW > 0 {
			titleW -= userW + 1
		}
		for pos := m.top; pos < min(len(m.view), m.top+rows); pos++ {
			e := m.data.Entries[m.view[pos]]
			base, dim, mark, marker := sFg, sDim, sMark, sAcc.Render("  ")
			if pos == m.sel {
				base = sSel
				dim = sSel
				mark = sMark.Background(cSel)
				marker = sSel.Foreground(cAcc).Render("› ")
			}
			line := marker + hl(e.Title, words, titleW, base, mark, false) + base.Render(" ")
			if userW > 0 {
				user := e.Username
				if user == "" {
					user = "—"
				}
				line += hl(user, words, userW, dim, mark, false) + base.Render(" ")
			}
			line += hl(e.Folder, words, folderW, dim, mark, true)
			lines = append(lines, line)
		}
	}
	return sBox.Width(w - 2).Render(fitLines(lines, rows))
}

func (m *Model) renderDetails(w, h int) string {
	inner, rows := max(10, w-4), max(1, h-2)
	e := m.current()
	if e == nil {
		return sBox.Width(w - 2).Render(fitLines([]string{sDim.Render(i18n.T("Нет выбранной записи"))}, rows))
	}
	lines := []string{sBrand.Render(ansi.Truncate(e.Title, inner, "…")), ""}
	lw := labelWidth(9, i18n.T("Логин"), i18n.T("Пароль"), i18n.T("Адрес"), i18n.T("Папка"), i18n.T("Изменён"))
	field := func(label, value string, st lipgloss.Style) {
		if value == "" {
			value, st = "—", sDim
		}
		lines = append(lines, sDim.Render(padRight(label, lw))+st.Render(ansi.Truncate(value, max(1, inner-lw), "…")))
	}
	field(i18n.T("Логин"), e.Username, sFg)
	if m.reveal {
		field(i18n.T("Пароль"), e.Password, sWarn)
	} else if e.Password == "" {
		field(i18n.T("Пароль"), "", sFg)
	} else {
		lines = append(lines, sDim.Render(padRight(i18n.T("Пароль"), lw))+sFg.Render("••••••••••••")+
			sDim.Render("  "+i18n.T("символов: {0}", len([]rune(e.Password)))))
	}
	field(i18n.T("Адрес"), e.URL, sFg)
	field(i18n.T("Папка"), e.Folder, sFg)
	updated := ""
	if !e.Updated.IsZero() {
		updated = formatTime(e.Updated.Local())
	}
	field(i18n.T("Изменён"), updated, sFg)
	if e.Notes != "" {
		lines = append(lines, "", sDim.Render(i18n.T("Заметки")))
		lines = append(lines, strings.Split(sFg.Width(inner).Render(e.Notes), "\n")...)
	}
	return sBox.Width(w - 2).Render(fitLines(lines, rows))
}

// ---------- форма ----------

func (m *Model) formInputWidth() int {
	return max(10, m.w-4-formLabelWidth()-2-1)
}

func formLabelWidth() int { return labelWidth(10, fieldNames()...) }

func (m *Model) viewForm() string {
	f := &m.form
	show := i18n.T("Показать")
	if f.reveal {
		show = i18n.T("Скрыть")
	}
	foot := keysBar([]keyHint{
		{"Tab", i18n.T("Следующее поле")}, {"Shift+Tab", i18n.T("Предыдущее")}, {"Ctrl+G", i18n.T("Сгенерировать")}, {"Ctrl+O", show},
		{"Enter", i18n.T("Сохранить")}, {"Esc", i18n.T("Отмена")},
	}, m.w)
	bodyH := max(3, m.h-2-len(foot))

	title := i18n.T("Новая запись")
	if f.id != "" {
		title = i18n.T("Изменить «{0}»", f.orig)
	}
	lines := []string{sBrand.Render(ansi.Truncate(title, max(1, m.w-4), "…")), ""}
	lw := formLabelWidth()
	for i, name := range fieldNames() {
		marker, label := "  ", sDim.Render(padRight(name, lw))
		if i == f.focus {
			marker, label = sAcc.Render("› "), sHi.Render(padRight(name, lw))
		}
		lines = append(lines, marker+label+f.inputs[i].View())
		if i == fPass {
			hint := i18n.T("Ctrl+G — сгенерировать: {0} символов без похожих I, l, 1, O, 0", gen.DefaultLength)
			if f.generated {
				hint = i18n.T("Сгенерирован: {0} символов, около {1} бит", gen.DefaultLength, gen.Bits(gen.DefaultLength))
			}
			lines = append(lines, strings.Repeat(" ", lw+2)+sDim.Render(ansi.Truncate(hint, max(1, m.w-6-lw), "…")))
		}
	}
	box := sBox.Width(m.w - 2).Render(fitLines(lines, bodyH-2))

	status := m.statusLine()
	if f.err != "" {
		status = sErr.Render(f.err)
	}
	return strings.Join([]string{m.header(), box, status, strings.Join(foot, "\n")}, "\n")
}

// ---------- помощники ----------

func keysBar(keys []keyHint, width int) []string {
	var lines []string
	cur := ""
	for _, k := range keys {
		item := sKey.Render(" "+k.key+" ") + " " + sDim.Render(k.label)
		switch {
		case cur == "":
			cur = item
		case ansi.StringWidth(cur)+2+ansi.StringWidth(item) > width:
			lines = append(lines, cur)
			cur = item
		default:
			cur += "  " + item
		}
	}
	return append(lines, cur)
}

// spread ставит left слева, right справа в строке шириной w.
func spread(left, right string, w int) string {
	gap := w - ansi.StringWidth(left) - ansi.StringWidth(right)
	if gap < 1 {
		return ansi.Truncate(left, w, "…")
	}
	return left + strings.Repeat(" ", gap) + right
}

// labelWidth — ширина колонки с подписями: не меньше w, иначе по самой длинной.
func labelWidth(w int, labels ...string) int {
	for _, l := range labels {
		w = max(w, ansi.StringWidth(l)+2)
	}
	return w
}

func formatTime(t time.Time) string {
	if i18n.Lang() == i18n.Source {
		return t.Format("02.01.2006 15:04")
	}
	return t.Format("2006-01-02 15:04")
}

func padRight(s string, w int) string {
	return s + strings.Repeat(" ", max(0, w-ansi.StringWidth(s)))
}

// fitLines обрезает или дополняет пустыми строками до n строк,
// чтобы рамка не меняла высоту.
func fitLines(lines []string, n int) string {
	if len(lines) > n {
		lines = lines[:n]
	}
	for len(lines) < n {
		lines = append(lines, "")
	}
	return strings.Join(lines, "\n")
}

// hl обрезает text до ширины w, подсвечивает совпадения со словами поиска
// и дополняет пробелами до w (слева, если right).
func hl(text string, words []string, w int, base, mark lipgloss.Style, right bool) string {
	if w <= 0 {
		return ""
	}
	t := ansi.Truncate(text, w, "…")
	r := []rune(t)
	lr := make([]rune, len(r))
	for i, c := range r {
		lr[i] = unicode.ToLower(c)
	}
	marks := make([]bool, len(r))
	for _, wd := range words {
		wr := []rune(wd)
		for i := 0; i+len(wr) <= len(lr); i++ {
			if string(lr[i:i+len(wr)]) == wd {
				for j := range wr {
					marks[i+j] = true
				}
			}
		}
	}
	var b strings.Builder
	for i := 0; i < len(r); {
		j := i
		for j < len(r) && marks[j] == marks[i] {
			j++
		}
		if marks[i] {
			b.WriteString(mark.Render(string(r[i:j])))
		} else {
			b.WriteString(base.Render(string(r[i:j])))
		}
		i = j
	}
	pad := base.Render(strings.Repeat(" ", max(0, w-ansi.StringWidth(t))))
	if right {
		return pad + b.String()
	}
	return b.String() + pad
}
