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
	if m.help {
		return m.viewHelp()
	}
	return m.viewList()
}

// ---------- экран блокировки ----------

func (m *Model) viewLock() string {
	lines := []string{sBrand.Render(i18n.T("app.banner")), ""}
	if m.creating {
		lines = append(lines, sFg.Render(i18n.T("vault.new")), sDim.Render(ansi.Truncate(m.cfg.Path, 48, "…")))
	} else {
		lines = append(lines, sDim.Render(fileInfo(m.cfg.Path)))
	}
	lw := labelWidth(15, i18n.T("master.label"), i18n.T("master.repeat"))
	lines = append(lines, "", sDim.Render(padRight(i18n.T("master.label"), lw))+m.pw.View())
	if m.creating {
		lines = append(lines, sDim.Render(padRight(i18n.T("master.repeat"), lw))+m.pw2.View())
	}
	msg, kind := m.lockMsg, m.lockKind
	if msg == "" && m.creating {
		msg = i18n.T("master.rules_min", vault.MinMasterLen)
	}
	lines = append(lines, "", kindStyle(kind).Width(46).Render(msg))
	box := sBox.Padding(1, 3).Render(strings.Join(lines, "\n"))

	keys := []keyHint{{"Enter", i18n.T("action.open")}}
	if m.creating {
		keys = []keyHint{{"Tab", i18n.T("action.next_field")}, {"Enter", i18n.T("action.create_vault")}}
	}
	keys = append(keys, keyHint{"Ctrl+Q", i18n.T("action.quit")})
	foot := keysBar(keys, m.w)
	area := lipgloss.Place(m.w, max(1, m.h-len(foot)), lipgloss.Center, lipgloss.Center, box)
	return area + "\n" + strings.Join(foot, "\n")
}

func fileInfo(path string) string {
	st, err := os.Stat(path)
	if err != nil {
		return filepath.Base(path)
	}
	return i18n.T("backup.info", filepath.Base(path), humanSize(st.Size()), formatTime(st.ModTime()))
}

func humanSize(n int64) string {
	switch {
	case n < 1024:
		return i18n.T("size.bytes", n)
	case n < 1024*1024:
		return i18n.T("size.kb", (n+1023)/1024)
	}
	return i18n.T("size.mb", fmt.Sprintf("%.1f", float64(n)/1024/1024))
}

// ---------- список ----------

// Внизу только частые клавиши, остальные показывает F1.
func (m *Model) listKeys() []keyHint {
	return []keyHint{
		{"Enter", i18n.T("field.password")}, {"Ctrl+B", i18n.T("field.username")}, {"Ctrl+A", i18n.T("editor.new_title")},
		{"Ctrl+E", i18n.T("action.edit")}, {"F1", i18n.T("keys.all")},
	}
}

func (m *Model) viewHelp() string {
	groups := []struct {
		title string
		keys  []keyHint
	}{
		{i18n.T("keys.entry"), []keyHint{
			{"Enter", i18n.T("action.copy_password")}, {"Ctrl+B", i18n.T("action.copy_username")}, {"Ctrl+O", i18n.T("action.show_password")},
			{"Ctrl+E", i18n.T("action.edit")}, {"Ctrl+D", i18n.T("action.delete")},
		}},
		{i18n.T("keys.vault"), []keyHint{
			{"Ctrl+A", i18n.T("editor.new_title")}, {"Ctrl+P", i18n.T("action.import")},
			{"Ctrl+L", i18n.T("action.lock")}, {"Ctrl+Q", i18n.T("action.quit")},
		}},
		{i18n.T("list.search"), []keyHint{
			{i18n.T("keys.letters"), i18n.T("keys.type")}, {"↑ ↓", i18n.T("keys.choose")}, {"Esc", i18n.T("keys.reset")},
		}},
	}
	foot := keysBar([]keyHint{{"Esc", i18n.T("action.back_to_list")}}, m.w)
	rows := max(1, m.h-3-len(foot)) // строка заголовка и рамка
	inner := max(10, m.w-4)
	columns := 1
	if inner >= 90 {
		columns = len(groups)
	}
	width := inner / columns
	var blocks []string
	for _, g := range groups {
		lines := []string{sBrand.Render(g.title)}
		for _, k := range g.keys {
			lines = append(lines, sHi.Render(padRight(k.key, 9))+sDim.Render(ansi.Truncate(k.label, max(1, width-10), "…")))
		}
		blocks = append(blocks, lipgloss.NewStyle().Width(width).Render(strings.Join(lines, "\n")))
	}
	body := lipgloss.JoinHorizontal(lipgloss.Top, blocks...)
	if columns == 1 {
		gap := "\n"
		if rows >= 17 { // хватает места на пустые строки между группами
			gap = "\n\n"
		}
		body = strings.Join(blocks, gap)
	}
	box := sBox.Width(m.w - 2).Render(fitLines(strings.Split(body, "\n"), rows))
	return strings.Join([]string{m.header(), box, strings.Join(foot, "\n")}, "\n")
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
	left := sBrand.Render(i18n.T("app.banner")) + "  " + sDim.Render(i18n.T("list.summary", filepath.Base(m.cfg.Path), n))
	right := ""
	if m.cfg.LockAfter > 0 {
		rest := max(0, m.cfg.LockAfter-m.now().Sub(m.lastKey))
		s := int(math.Ceil(rest.Seconds()))
		right = sDim.Render(i18n.T("status.locks_in", fmt.Sprintf("%d:%02d", s/60, s%60)))
	}
	return spread(left, right, m.w)
}

func (m *Model) searchLine() string {
	left := sAcc.Render(i18n.T("list.search") + " › ")
	if m.query == "" {
		left += sAcc.Render("▌") + sDim.Render(" "+i18n.T("list.search_fields"))
	} else {
		left += sHi.Render(m.query) + sAcc.Render("▌")
	}
	total := 0
	if m.data != nil {
		total = len(m.data.Entries)
	}
	return spread(left, sDim.Render(i18n.T("list.position", len(m.view), total)), m.w)
}

func (m *Model) statusLine() string {
	var s string
	switch {
	case m.confirmID != "":
		title := ""
		if i := m.data.Index(m.confirmID); i >= 0 {
			title = m.data.Entries[i].Title
		}
		s = sWarn.Render(i18n.T("entry.delete_question", title))
	case m.status != "":
		s = kindStyle(m.statusKind).Render(m.status)
	case m.clipTok.Valid():
		left := max(0, int(math.Ceil(m.clipUntil.Sub(m.now()).Seconds())))
		total := max(1, int(m.cfg.ClipFor.Seconds()))
		const cells = 10
		f := min(cells, cells*left/total)
		s = sAcc.Render("✓ "+i18n.T("status.clipboard", m.clipWhat, left)+" ") +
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
			sDim.Render(i18n.T("list.empty")),
			sDim.Render(i18n.T("list.empty_add_hint")),
			sDim.Render(i18n.T("list.empty_import_hint")),
		}
	case len(m.view) == 0:
		lines = []string{
			sDim.Render(ansi.Truncate(i18n.T("list.no_match_query", m.query), inner, "…")),
			sDim.Render(i18n.T("list.no_match_hint")),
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
		return sBox.Width(w - 2).Render(fitLines([]string{sDim.Render(i18n.T("entry.none_selected"))}, rows))
	}
	lines := []string{sBrand.Render(ansi.Truncate(e.Title, inner, "…")), ""}
	lw := labelWidth(9, i18n.T("field.username"), i18n.T("field.password"), i18n.T("field.url"), i18n.T("field.folder"), i18n.T("field.updated"))
	// Клавиша, которая копирует поле, подписана справа от него.
	add := func(label, value, key string) {
		room := max(1, inner-lw)
		if key != "" && room > len(key)+8 {
			lines = append(lines, spread(sDim.Render(padRight(label, lw))+ansi.Truncate(value, room-len(key)-1, "…"), sAcc.Render(key), inner))
			return
		}
		lines = append(lines, sDim.Render(padRight(label, lw))+ansi.Truncate(value, room, "…"))
	}
	field := func(label, value, key string, st lipgloss.Style) {
		if value == "" {
			value, key, st = "—", "", sDim
		}
		add(label, st.Render(value), key)
	}
	field(i18n.T("field.username"), e.Username, "Ctrl+B", sFg)
	if m.reveal {
		field(i18n.T("field.password"), e.Password, "Enter", sWarn)
	} else if e.Password == "" {
		field(i18n.T("field.password"), "", "", sFg)
	} else {
		add(i18n.T("field.password"), sFg.Render("••••••••••••"), "Enter")
	}
	field(i18n.T("field.url"), e.URL, "", sFg)
	field(i18n.T("field.folder"), e.Folder, "", sFg)
	updated := ""
	if !e.Updated.IsZero() {
		updated = formatTime(e.Updated.Local())
	}
	field(i18n.T("field.updated"), updated, "", sFg)
	if e.Notes != "" {
		lines = append(lines, "", sDim.Render(i18n.T("field.notes")))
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
	show := i18n.T("action.show")
	if f.reveal {
		show = i18n.T("action.hide")
	}
	foot := keysBar([]keyHint{
		{"Tab", i18n.T("action.following_field")}, {"Shift+Tab", i18n.T("action.previous_field")}, {"Ctrl+G", i18n.T("action.generate")}, {"Ctrl+O", show},
		{"Enter", i18n.T("action.save")}, {"Esc", i18n.T("action.cancel")},
	}, m.w)
	bodyH := max(3, m.h-2-len(foot))

	title := i18n.T("editor.new_title")
	if f.id != "" {
		title = i18n.T("editor.edit_named", f.orig)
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
			hint := i18n.T("editor.generate_hint", gen.DefaultLength)
			if f.generated {
				hint = i18n.T("editor.generated_strength", gen.DefaultLength, gen.Bits(gen.DefaultLength))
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
