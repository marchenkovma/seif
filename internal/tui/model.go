// Package tui — консольный интерфейс Сейфа.
package tui

import (
	"errors"
	"io/fs"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"seif/internal/clip"
	"seif/internal/gen"
	"seif/internal/i18n"
	"seif/internal/vault"
)

// Config — настройки запуска.
type Config struct {
	Path      string        // файл базы
	LockAfter time.Duration // автоблокировка после бездействия, 0 — выключена
	ClipFor   time.Duration // через сколько очищать буфер обмена
}

type screen int

const (
	screenLock screen = iota
	screenList
	screenForm
	screenImport
)

type statusKind int

const (
	kindInfo statusKind = iota
	kindOK
	kindWarn
	kindErr
)

type (
	tickMsg   time.Time
	openedMsg struct {
		store   *vault.Store
		data    *vault.Data
		err     error
		created bool
	}
)

// Model — состояние программы.
type Model struct {
	cfg  Config
	w, h int
	scr  screen

	// экран блокировки
	pw, pw2  textinput.Model
	creating bool
	busy     bool
	lockMsg  string
	lockKind statusKind

	store *vault.Store
	data  *vault.Data

	// список
	query     string
	view      []int // индексы записей, подходящих под поиск
	sel, top  int
	reveal    bool
	confirmID string

	form form
	imp  importForm

	status      string
	statusKind  statusKind
	statusUntil time.Time

	clipTok   clip.Token
	clipUntil time.Time
	clipWhat  string

	lastKey time.Time
	now     func() time.Time
}

// New создаёт модель. Если файла базы нет, первым экраном будет создание базы.
func New(cfg Config) *Model {
	m := &Model{cfg: cfg, now: time.Now}
	m.lastKey = m.now()
	m.pw = passwordInput()
	m.pw2 = passwordInput()
	m.resetLock("")
	return m
}

func passwordInput() textinput.Model {
	ti := textinput.New()
	ti.Prompt = ""
	ti.EchoMode = textinput.EchoPassword
	ti.EchoCharacter = '●'
	ti.CharLimit = 256
	ti.Width = 30
	return ti
}

func tick() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg { return tickMsg(t) })
}

// Init запускает таймер и мигание курсора.
func (m *Model) Init() tea.Cmd {
	return tea.Batch(textinput.Blink, tick(), tea.SetWindowTitle(i18n.T("Сейф")))
}

// Update обрабатывает клавиши и события.
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		m.form.setWidth(m.formInputWidth())
		m.imp.input.Width = m.formInputWidth()
		return m, nil
	case tickMsg:
		m.onTick(time.Time(msg))
		return m, tick()
	case openedMsg:
		m.onOpened(msg)
		return m, nil
	case tea.KeyMsg:
		var ok bool
		if msg, ok = normalizeKey(msg); !ok {
			return m, nil
		}
		m.lastKey = m.now()
		if s := msg.String(); s == "ctrl+q" || s == "ctrl+c" {
			m.Shutdown()
			return m, tea.Quit
		}
		switch m.scr {
		case screenLock:
			return m, m.keyLock(msg)
		case screenList:
			return m, m.keyList(msg)
		case screenForm:
			return m, m.keyForm(msg)
		case screenImport:
			return m, m.keyImport(msg)
		}
	}
	// Остальное (мигание курсора) — активному полю ввода.
	var cmd tea.Cmd
	switch m.scr {
	case screenLock:
		if m.pw2.Focused() {
			m.pw2, cmd = m.pw2.Update(msg)
		} else {
			m.pw, cmd = m.pw.Update(msg)
		}
	case screenForm:
		cmd = m.form.update(msg)
	case screenImport:
		m.imp.input, cmd = m.imp.input.Update(msg)
	}
	return m, cmd
}

// Shutdown убирает пароль из буфера (если он там ещё наш) и затирает ключ.
func (m *Model) Shutdown() {
	m.clearClip()
	m.store.Close()
	m.store, m.data = nil, nil
}

func (m *Model) onTick(t time.Time) {
	if m.store != nil && m.cfg.LockAfter > 0 && t.Sub(m.lastKey) >= m.cfg.LockAfter {
		m.lock(i18n.T("Автоблокировка: {0} без нажатий", humanDuration(m.cfg.LockAfter)))
		return
	}
	if m.scr == screenList && m.confirmID == "" && !m.sync() {
		return
	}
	if m.clipTok.Valid() && !t.Before(m.clipUntil) {
		m.clearClip()
		m.setStatus(i18n.T("Буфер обмена очищен"), kindInfo, 4*time.Second)
	}
	if m.status != "" && !m.statusUntil.IsZero() && t.After(m.statusUntil) {
		m.status = ""
	}
}

func (m *Model) setStatus(text string, k statusKind, d time.Duration) {
	m.status, m.statusKind = text, k
	m.statusUntil = time.Time{}
	if d > 0 {
		m.statusUntil = m.now().Add(d)
	}
}

// ---------- блокировка ----------

func (m *Model) resetLock(msg string) {
	m.scr = screenLock
	m.creating = !vault.Exists(m.cfg.Path)
	m.busy = false
	m.pw.Reset()
	m.pw2.Reset()
	m.pw2.Blur()
	m.pw.Focus()
	m.lockMsg, m.lockKind = msg, kindInfo
}

func (m *Model) lock(msg string) {
	m.Shutdown()
	m.query, m.view, m.sel, m.top = "", nil, 0, 0
	m.reveal, m.confirmID = false, ""
	m.form = form{}
	m.imp = importForm{}
	m.status = ""
	m.resetLock(msg)
}

func (m *Model) keyLock(msg tea.KeyMsg) tea.Cmd {
	if m.busy {
		return nil
	}
	switch msg.String() {
	case "enter":
		if m.creating && m.pw.Focused() {
			if m.checkNewMaster(false) {
				m.pw.Blur()
				m.pw2.Focus()
			}
			return nil
		}
		return m.submitLock()
	case "tab", "shift+tab", "up", "down":
		if m.creating {
			if m.pw.Focused() {
				m.pw.Blur()
				m.pw2.Focus()
			} else {
				m.pw2.Blur()
				m.pw.Focus()
			}
		}
		return nil
	}
	var cmd tea.Cmd
	if m.pw2.Focused() {
		m.pw2, cmd = m.pw2.Update(msg)
	} else {
		m.pw, cmd = m.pw.Update(msg)
	}
	if m.lockKind == kindErr {
		m.lockMsg = ""
	}
	return cmd
}

// checkNewMaster проверяет новый мастер-пароль; both — проверять и совпадение.
func (m *Model) checkNewMaster(both bool) bool {
	pw := m.pw.Value()
	if utf8.RuneCountInString(pw) < vault.MinMasterLen {
		m.lockMsg = i18n.T("Нужно не меньше {0} символов. Удобно взять 4–5 случайных слов.", vault.MinMasterLen)
		m.lockKind = kindErr
		return false
	}
	if both && m.pw2.Value() != pw {
		m.lockMsg, m.lockKind = i18n.T("Пароли не совпадают, введите второй раз заново"), kindErr
		m.pw2.Reset()
		m.pw.Blur()
		m.pw2.Focus()
		return false
	}
	return true
}

func (m *Model) submitLock() tea.Cmd {
	if m.pw.Value() == "" {
		m.lockMsg, m.lockKind = i18n.T("Введите мастер-пароль"), kindErr
		return nil
	}
	if m.creating && !m.checkNewMaster(true) {
		return nil
	}
	master := []byte(m.pw.Value())
	m.pw.Reset()
	m.pw2.Reset()
	m.busy = true
	m.lockMsg, m.lockKind = i18n.T("Получаю ключ из мастер-пароля (Argon2id)…"), kindInfo
	path, creating := m.cfg.Path, m.creating
	return func() tea.Msg {
		defer clear(master)
		var (
			s   *vault.Store
			d   *vault.Data
			err error
		)
		if creating {
			s, d, err = vault.Create(path, master, vault.DefaultKDF)
		} else {
			s, d, err = vault.Open(path, master)
		}
		return openedMsg{store: s, data: d, err: err, created: creating}
	}
}

func (m *Model) onOpened(msg openedMsg) {
	m.busy = false
	if msg.err != nil {
		text := msg.err.Error()
		if errors.Is(msg.err, fs.ErrNotExist) {
			text = i18n.T("Файл базы не найден: {0}", m.cfg.Path)
		}
		m.lockMsg, m.lockKind = text, kindErr
		m.pw2.Blur()
		m.pw.Focus()
		return
	}
	m.store, m.data = msg.store, msg.data
	m.scr = screenList
	m.lastKey = m.now()
	m.refresh()
	switch {
	case msg.created:
		m.setStatus(i18n.T("База создана: {0}. Ctrl+A — добавить первую запись", m.cfg.Path), kindOK, 10*time.Second)
	case m.cleanEntries() > 0:
		if m.save() {
			m.setStatus(i18n.T("Из записей убраны невидимые символы, которые туда попали из-за ошибки с Ctrl"), kindWarn, 8*time.Second)
		}
	default:
		n := len(m.data.Entries)
		m.setStatus(i18n.T("База открыта, записей: {0}", n), kindInfo, 4*time.Second)
	}
}

// cleanEntries убирает управляющие символы из полей записей
// и возвращает, сколько записей изменилось.
func (m *Model) cleanEntries() int {
	n := 0
	for i := range m.data.Entries {
		e := &m.data.Entries[i]
		fields := []*string{&e.Title, &e.Username, &e.Password, &e.URL, &e.Folder, &e.Notes}
		changed := false
		for _, f := range fields {
			if c := cleanText(*f); c != *f {
				*f, changed = c, true
			}
		}
		if changed {
			n++
		}
	}
	if n > 0 {
		m.refresh()
	}
	return n
}

// ---------- список ----------

func (m *Model) refresh() {
	if m.data == nil {
		m.view = nil
		return
	}
	m.view = m.data.Search(m.query)
	m.sel = max(0, min(m.sel, len(m.view)-1))
}

func (m *Model) current() *vault.Entry {
	if m.data == nil || len(m.view) == 0 {
		return nil
	}
	return &m.data.Entries[m.view[m.sel]]
}

func (m *Model) move(d int) {
	if len(m.view) == 0 {
		return
	}
	m.sel = max(0, min(len(m.view)-1, m.sel+d))
	m.reveal = false
}

func (m *Model) keyList(msg tea.KeyMsg) tea.Cmd {
	if m.confirmID != "" {
		id := m.confirmID
		m.confirmID = ""
		if msg.Type == tea.KeyRunes && len(msg.Runes) == 1 && slices.Contains([]rune{'y', 'Y', 'д', 'Д'}, msg.Runes[0]) {
			m.deleteEntry(id)
		} else {
			m.setStatus(i18n.T("Удаление отменено"), kindInfo, 3*time.Second)
		}
		return nil
	}

	switch msg.String() {
	case "up":
		m.move(-1)
	case "down":
		m.move(1)
	case "pgup":
		m.move(-max(1, m.listRows()-1))
	case "pgdown":
		m.move(max(1, m.listRows()-1))
	case "home":
		m.move(-len(m.view))
	case "end":
		m.move(len(m.view))
	case "enter":
		m.copyField(false)
	case "ctrl+b":
		m.copyField(true)
	case "ctrl+o":
		if m.current() != nil {
			m.reveal = !m.reveal
		}
	case "ctrl+a":
		m.openForm(nil)
	case "ctrl+p":
		m.openImport()
	case "ctrl+e":
		if e := m.current(); e != nil {
			m.openForm(e)
		} else {
			m.setStatus(i18n.T("Нет выбранной записи"), kindErr, 4*time.Second)
		}
	case "ctrl+d":
		if e := m.current(); e != nil {
			m.confirmID = e.ID
		} else {
			m.setStatus(i18n.T("Нет выбранной записи"), kindErr, 4*time.Second)
		}
	case "ctrl+l":
		m.lock(i18n.T("Заблокировано"))
	case "esc":
		m.query, m.sel, m.top = "", 0, 0
		m.refresh()
	case "backspace", "ctrl+h":
		if r := []rune(m.query); len(r) > 0 {
			m.query = string(r[:len(r)-1])
			m.sel, m.top = 0, 0
			m.refresh()
		}
	case "ctrl+w":
		m.query, m.sel, m.top = "", 0, 0
		m.refresh()
	default:
		if (msg.Type == tea.KeyRunes || msg.Type == tea.KeySpace) && !msg.Alt {
			m.query += strings.Map(func(r rune) rune {
				if r == '\n' || r == '\r' || r == '\t' {
					return ' '
				}
				return r
			}, string(msg.Runes))
			m.sel, m.top, m.reveal = 0, 0, false
			m.refresh()
		}
	}
	return nil
}

func (m *Model) copyField(login bool) {
	e := m.current()
	if e == nil {
		m.setStatus(i18n.T("Нет выбранной записи"), kindErr, 4*time.Second)
		return
	}
	value, what, empty := e.Password, i18n.T("Пароль «{0}»", e.Title), i18n.T("У записи «{0}» нет пароля", e.Title)
	if login {
		value, what, empty = e.Username, i18n.T("Логин «{0}»", e.Title), i18n.T("У записи «{0}» нет логина", e.Title)
	}
	if value == "" {
		m.setStatus(empty, kindErr, 4*time.Second)
		return
	}
	tok, err := clip.Set(value)
	if err != nil {
		m.setStatus(err.Error(), kindErr, 8*time.Second)
		return
	}
	m.clipTok = tok
	m.clipUntil = m.now().Add(m.cfg.ClipFor)
	m.clipWhat = what
	m.status = ""
}

func (m *Model) clearClip() {
	if !m.clipTok.Valid() {
		return
	}
	if err := clip.ClearIf(m.clipTok); err != nil {
		m.setStatus(i18n.T("Не удалось очистить буфер обмена: {0}", err), kindErr, 8*time.Second)
	}
	m.clipTok = clip.Token{}
	m.clipWhat = ""
}

// sync подхватывает изменения, сделанные в файле другой программой (обычно
// расширением Chrome). Возвращает false, если базу пришлось заблокировать.
func (m *Model) sync() bool {
	if m.store == nil {
		return true
	}
	d, err := m.store.Reload()
	if errors.Is(err, vault.ErrWrongPassword) {
		m.lock(i18n.T("У базы сменился мастер-пароль, откройте её заново"))
		return false
	}
	if err != nil || d == nil {
		return true // если файл недоступен, об этом скажет сохранение
	}
	id := ""
	if e := m.current(); e != nil {
		id = e.ID
	}
	m.data = d
	m.refresh()
	for pos, i := range m.view {
		if m.data.Entries[i].ID == id {
			m.sel = pos
		}
	}
	m.setStatus(i18n.T("База изменена в браузере, список обновлён"), kindInfo, 4*time.Second)
	return true
}

func (m *Model) save() bool {
	if err := m.store.Save(m.data); err != nil {
		m.setStatus(i18n.T("Не удалось сохранить файл: {0}. Изменение пока только в памяти", err), kindErr, 0)
		return false
	}
	return true
}

func (m *Model) deleteEntry(id string) {
	if !m.sync() {
		return
	}
	i := m.data.Index(id)
	if i < 0 {
		return
	}
	title := m.data.Entries[i].Title
	m.data.Entries = slices.Delete(m.data.Entries, i, i+1)
	m.refresh()
	if m.save() {
		m.setStatus(i18n.T("Запись «{0}» удалена", title), kindWarn, 5*time.Second)
	}
}

// selectID ставит курсор на запись; если её скрывает поиск, сбрасывает поиск.
func (m *Model) selectID(id string) {
	for pass := 0; pass < 2; pass++ {
		for pos, i := range m.view {
			if m.data.Entries[i].ID == id {
				m.sel = pos
				return
			}
		}
		m.query = ""
		m.refresh()
	}
}

// ---------- форма ----------

func fieldNames() []string {
	return []string{i18n.T("Название"), i18n.T("Логин"), i18n.T("Пароль"), i18n.T("Адрес"), i18n.T("Папка"), i18n.T("Заметки")}
}

const (
	fTitle = iota
	fUser
	fPass
	fURL
	fFolder
	fNotes
)

type form struct {
	id        string // пусто — новая запись
	orig      string
	updated   time.Time // чтобы заметить правку этой же записи в браузере
	inputs    []textinput.Model
	focus     int
	reveal    bool
	generated bool
	err       string
}

func (m *Model) openForm(e *vault.Entry) {
	f := form{}
	vals := make([]string, fNotes+1)
	if e != nil {
		f.id, f.orig, f.updated = e.ID, e.Title, e.Updated
		vals = []string{e.Title, e.Username, e.Password, e.URL, e.Folder, e.Notes}
	}
	for i := range vals {
		ti := textinput.New()
		ti.Prompt = ""
		ti.CharLimit = 2048
		ti.SetValue(vals[i])
		if i == fPass {
			ti.EchoMode = textinput.EchoPassword
			ti.EchoCharacter = '•'
		}
		f.inputs = append(f.inputs, ti)
	}
	f.setWidth(m.formInputWidth())
	f.setFocus(0)
	m.form = f
	m.scr = screenForm
	m.confirmID = ""
}

func (f *form) setFocus(i int) {
	n := len(f.inputs)
	f.focus = (i%n + n) % n
	for j := range f.inputs {
		if j == f.focus {
			f.inputs[j].Focus()
		} else {
			f.inputs[j].Blur()
		}
	}
}

func (f *form) setReveal(on bool) {
	f.reveal = on
	if on {
		f.inputs[fPass].EchoMode = textinput.EchoNormal
	} else {
		f.inputs[fPass].EchoMode = textinput.EchoPassword
	}
}

func (f *form) setWidth(w int) {
	for i := range f.inputs {
		f.inputs[i].Width = w
	}
}

func (f *form) update(msg tea.Msg) tea.Cmd {
	if len(f.inputs) == 0 {
		return nil
	}
	var cmd tea.Cmd
	f.inputs[f.focus], cmd = f.inputs[f.focus].Update(msg)
	return cmd
}

func (m *Model) keyForm(msg tea.KeyMsg) tea.Cmd {
	f := &m.form
	switch msg.String() {
	case "esc":
		m.form = form{}
		m.scr = screenList
		m.setStatus(i18n.T("Изменения не сохранены"), kindInfo, 3*time.Second)
		return nil
	case "enter":
		m.saveForm()
		return nil
	case "tab", "down":
		f.setFocus(f.focus + 1)
		return nil
	case "shift+tab", "up":
		f.setFocus(f.focus - 1)
		return nil
	case "ctrl+g":
		p, err := gen.Password(gen.DefaultLength)
		if err != nil {
			f.err = err.Error()
			return nil
		}
		f.inputs[fPass].SetValue(p)
		f.generated = true
		f.setReveal(true)
		f.setFocus(fPass)
		return nil
	case "ctrl+o":
		f.setReveal(!f.reveal)
		return nil
	case "ctrl+l":
		m.lock(i18n.T("Заблокировано"))
		return nil
	}
	before := f.inputs[f.focus].Value()
	cmd := f.update(msg)
	if f.inputs[f.focus].Value() != before {
		f.err = ""
		if f.focus == fPass {
			f.generated = false
		}
	}
	return cmd
}

func (m *Model) saveForm() {
	f := &m.form
	v := func(i int) string { return cleanText(f.inputs[i].Value()) }
	title := strings.TrimSpace(v(fTitle))
	if title == "" {
		f.err = i18n.T("Укажите название записи")
		f.setFocus(fTitle)
		return
	}
	if !m.sync() {
		return
	}
	now := m.now()
	id := f.id
	if id == "" {
		e := vault.Entry{
			ID: vault.NewID(), Title: title, Username: strings.TrimSpace(v(fUser)), Password: v(fPass),
			URL: strings.TrimSpace(v(fURL)), Folder: strings.TrimSpace(v(fFolder)), Notes: v(fNotes),
			Created: now, Updated: now,
		}
		m.data.Entries = append(m.data.Entries, e)
		id = e.ID
	} else {
		i := m.data.Index(id)
		if i < 0 {
			f.err = i18n.T("Запись уже удалена")
			return
		}
		e := &m.data.Entries[i]
		if !e.Updated.Equal(f.updated) {
			f.err = i18n.T("Эту запись тем временем изменили в браузере. Нажмите Esc и откройте её заново")
			return
		}
		e.Title, e.Username, e.Password = title, strings.TrimSpace(v(fUser)), v(fPass)
		e.URL, e.Folder, e.Notes = strings.TrimSpace(v(fURL)), strings.TrimSpace(v(fFolder)), v(fNotes)
		e.Updated = now
	}
	m.form = form{}
	m.scr = screenList
	m.reveal = false
	m.refresh()
	m.selectID(id)
	if m.save() {
		m.setStatus(i18n.T("Запись «{0}» сохранена", title), kindOK, 4*time.Second)
	}
}

// ---------- мелочи ----------

func humanDuration(d time.Duration) string {
	if d%time.Minute == 0 {
		return i18n.T("{0} мин", int(d.Minutes()))
	}
	return i18n.T("{0} с", int(d.Seconds()))
}
