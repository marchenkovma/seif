// Package bridge — общий для обоих вариантов расширения Chrome протокол.
// Один и тот же код работает в seif.exe (Native Messaging) и в WebAssembly.
//
// Список записей никогда не содержит паролей: пароль отдаётся по одному,
// по явному действию пользователя.
//
// Как сохраняются изменения, описано в edit.go.
package bridge

import (
	"errors"
	"io/fs"
	"slices"
	"strings"
	"time"

	"seif/internal/i18n"
	"seif/internal/vault"
)

// Request — запрос от расширения.
type Request struct {
	ID       int     `json:"id"`
	Op       string  `json:"op"`             // status, touch, unlock, lock, list, folders, copy, fill и команды из edit.go
	Lang     string  `json:"lang,omitempty"` // язык сообщений, если его знает только расширение
	Password string  `json:"password,omitempty"`
	Query    string  `json:"query,omitempty"`
	TabURL   string  `json:"tabUrl,omitempty"`
	Entry    string  `json:"entry,omitempty"`
	Field    string  `json:"field,omitempty"`  // для copy: username или password
	Data     *Entry  `json:"data,omitempty"`   // для save
	Folder   *string `json:"folder,omitempty"` // для list: только эта папка, "" — записи без папки
	CSV      []byte  `json:"csv,omitempty"`    // для import
}

// Folder — папка и число записей в ней. Пустое имя — записи без папки.
type Folder struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// Item — запись в списке, без пароля и заметок.
type Item struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Username string `json:"username"`
	URL      string `json:"url"`
	Folder   string `json:"folder"`
	Match    bool   `json:"match"` // запись подходит к открытому сайту
}

// Response — ответ расширению.
type Response struct {
	ID       int      `json:"id"`
	Error    string   `json:"error,omitempty"`
	Unlocked bool     `json:"unlocked"`
	Items    []Item   `json:"items,omitempty"`
	Total    int      `json:"total,omitempty"`
	Folders  []Folder `json:"folders,omitempty"` // list и folders: все папки базы
	Username string   `json:"username,omitempty"`
	Password string   `json:"password,omitempty"`
	Value    string   `json:"value,omitempty"`    // copy: положить в буфер должно расширение
	Copied   bool     `json:"copied,omitempty"`   // copy: значение уже в буфере
	Data     *Entry   `json:"data,omitempty"`     // get: запись целиком
	Entry    string   `json:"entry,omitempty"`    // save: ID записи
	Added    int      `json:"added,omitempty"`    // import
	Dup      int      `json:"dup,omitempty"`      // import: пропущено повторов
	Path     string   `json:"path,omitempty"`     // status: файл базы
	NoVault  bool     `json:"noVault,omitempty"`  // status: файла базы ещё нет
	Warnings []string `json:"warnings,omitempty"` // import
	File     []byte   `json:"file,omitempty"`     // новое содержимое файла: записать, затем commit
}

// maxItems ограничивает ответ: Chrome принимает от программы не больше 1 МиБ.
const maxItems = 200

var errNoEntry = i18n.Error("запись не найдена")

// Session — состояние между запросами. Вызывать из одной горутины.
type Session struct {
	// Path — файл базы. Если задан, база читается и пишется прямо в него.
	Path string
	// Load возвращает содержимое файла базы, когда Path не задан.
	Load func() ([]byte, error)
	// Copy кладёт текст в буфер обмена. Если nil, значение вернётся расширению.
	Copy func(text string) error
	// LockAfter — блокировка после бездействия, 0 — не блокировать.
	LockAfter time.Duration

	store *vault.Store
	data  *vault.Data
	used  time.Time

	// Ещё не записанное на диск изменение.
	nextStore *vault.Store
	nextData  *vault.Data
}

// Lock затирает ключ и забывает записи.
func (s *Session) Lock() {
	s.rollback()
	s.store.Close()
	s.store, s.data = nil, nil
}

// LockIfIdle блокирует базу, если ею не пользовались дольше LockAfter.
// Время берётся по обычным часам, чтобы учитывался и сон компьютера.
func (s *Session) LockIfIdle(now time.Time) {
	if s.data != nil && s.LockAfter > 0 && now.Round(0).Sub(s.used) >= s.LockAfter {
		s.Lock()
	}
}

// Handle выполняет запрос.
func (s *Session) Handle(r Request) Response {
	i18n.Use(r.Lang)
	now := time.Now()
	s.LockIfIdle(now)
	out, err := s.handle(r)
	if err != nil {
		out = Response{Error: err.Error()}
	}
	if s.data != nil && r.Op != "status" {
		s.used = now.Round(0)
	}
	out.ID, out.Unlocked = r.ID, s.data != nil
	return out
}

func (s *Session) open(master []byte) (*vault.Store, *vault.Data, error) {
	if s.Path != "" {
		store, data, err := vault.Open(s.Path, master)
		if errors.Is(err, fs.ErrNotExist) {
			err = i18n.Error("нет файла базы {0}", s.Path)
		}
		return store, data, err
	}
	raw, err := s.Load()
	if err != nil {
		return nil, nil, err
	}
	return vault.OpenBytes(raw, master)
}

// sync подхватывает изменения, сделанные в файле другой программой.
func (s *Session) sync() error {
	if s.Path == "" || s.data == nil {
		return nil
	}
	d, err := s.store.Reload()
	switch {
	case errors.Is(err, vault.ErrWrongPassword):
		s.Lock()
		return i18n.Error("У базы сменился мастер-пароль, откройте её заново")
	case err != nil:
		return i18n.Error("не удалось прочитать файл базы: {0}", err)
	case d != nil:
		s.data = d
	}
	return nil
}

func (s *Session) handle(r Request) (out Response, err error) {
	if r.Op != "status" && r.Op != "lock" && r.Op != "unlock" {
		if err := s.sync(); err != nil {
			return out, err
		}
	}
	switch r.Op {
	case "status":
		out.Path = s.Path
		out.NoVault = s.Path != "" && !vault.Exists(s.Path)
		return out, nil
	case "touch": // пользователь за программой: отсрочить автоблокировку
		return out, nil
	case "lock":
		s.Lock()
		return out, nil
	case "unlock":
		pw := []byte(r.Password)
		defer clear(pw)
		store, data, err := s.open(pw)
		if err != nil {
			return out, err
		}
		s.Lock()
		s.store, s.data = store, data
		return out, nil
	case "create", "commit", "rollback", "get", "save", "delete", "import", "generate":
		return s.edit(r)
	}

	if s.data == nil {
		return out, vault.ErrClosed
	}
	if r.Op == "list" {
		out.Items, out.Total = s.list(r.Query, r.TabURL, r.Folder)
	}
	if r.Op == "list" || r.Op == "folders" {
		out.Folders = folders(s.data)
		return out, nil
	}

	i := s.data.Index(r.Entry)
	if i < 0 {
		return out, errNoEntry
	}
	e := s.data.Entries[i]
	switch r.Op {
	case "fill":
		if !Match(e.URL, r.TabURL) {
			return out, i18n.Error("адрес записи не совпадает с открытым сайтом")
		}
		out.Username, out.Password = e.Username, e.Password
		return out, nil
	case "copy":
		var v string
		switch r.Field {
		case "username":
			v = e.Username
		case "password":
			v = e.Password
		default:
			return out, errors.New("unknown field")
		}
		if v == "" {
			return out, i18n.Error("поле пустое")
		}
		if s.Copy == nil {
			out.Value = v
			return out, nil
		}
		if err := s.Copy(v); err != nil {
			return out, err
		}
		out.Copied = true
		return out, nil
	}
	return out, errors.New("unknown command")
}

// list возвращает записи по запросу: сначала подходящие к открытому сайту.
func (s *Session) list(query, tabURL string, folder *string) ([]Item, int) {
	var match, rest []Item
	for _, i := range s.data.Search(query) {
		e := s.data.Entries[i]
		if folder != nil && e.Folder != *folder {
			continue
		}
		it := Item{ID: e.ID, Title: e.Title, Username: e.Username, URL: e.URL, Folder: e.Folder, Match: Match(e.URL, tabURL)}
		if it.Match {
			match = append(match, it)
		} else {
			rest = append(rest, it)
		}
	}
	all := append(match, rest...)
	return all[:min(len(all), maxItems)], len(all)
}

// folders возвращает папки по алфавиту, записи без папки — последними.
func folders(d *vault.Data) []Folder {
	count := map[string]int{}
	for _, e := range d.Entries {
		count[e.Folder]++
	}
	out := make([]Folder, 0, len(count))
	for name, n := range count {
		out = append(out, Folder{name, n})
	}
	slices.SortFunc(out, func(a, b Folder) int {
		if (a.Name == "") != (b.Name == "") {
			return strings.Compare(b.Name, a.Name)
		}
		if c := strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)); c != 0 {
			return c
		}
		return strings.Compare(a.Name, b.Name)
	})
	return out
}
