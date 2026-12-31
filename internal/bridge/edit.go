package bridge

import (
	"bytes"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"seif/internal/gen"
	"seif/internal/i18n"
	"seif/internal/importer"
	"seif/internal/vault"
)

// Entry — запись целиком, для формы редактирования.
type Entry struct {
	ID       string `json:"id"` // пустой у новой записи
	Title    string `json:"title"`
	Username string `json:"username"`
	Password string `json:"password"`
	URL      string `json:"url"`
	Folder   string `json:"folder"`
	Notes    string `json:"notes"`
	// Updated возвращается при сохранении без изменений: по нему видно,
	// что запись за время правки не изменили в другом окне.
	Updated time.Time `json:"updated,omitzero"`
}

const maxWarnings = 100

// edit выполняет команды, меняющие базу.
//
// Если задан Session.Path, изменение сразу пишется в файл. Иначе create, save,
// delete и import не трогают открытую базу: они возвращают новое содержимое
// файла. Когда расширение записало его на диск, оно посылает commit,
// а при ошибке — rollback. Так в памяти не бывает того, чего нет в файле.
func (s *Session) edit(r Request) (out Response, err error) {
	switch r.Op {
	case "generate":
		out.Password, err = gen.Password(gen.DefaultLength)
		return out, err
	case "rollback":
		s.rollback()
		return out, nil
	case "commit":
		if s.nextData == nil {
			return out, i18n.Error("нет изменений для сохранения")
		}
		if s.nextStore != s.store {
			s.store.Close()
		}
		s.store, s.data = s.nextStore, s.nextData
		s.nextStore, s.nextData = nil, nil
		return out, nil
	case "create":
		if utf8.RuneCountInString(r.Password) < vault.MinMasterLen {
			return out, i18n.Error("мастер-пароль должен быть не короче {0} символов", vault.MinMasterLen)
		}
		pw := []byte(r.Password)
		defer clear(pw)
		if s.Path != "" {
			store, data, err := vault.Create(s.Path, pw, vault.DefaultKDF)
			if err != nil {
				return out, err
			}
			s.Lock()
			s.store, s.data = store, data
			return out, nil
		}
		store, data, err := vault.New(pw, vault.DefaultKDF)
		if err != nil {
			return out, err
		}
		return s.prepare(store, data)
	}

	if s.data == nil {
		return out, vault.ErrClosed
	}
	next := &vault.Data{Entries: slices.Clone(s.data.Entries)}
	switch r.Op {
	case "get":
		i := s.data.Index(r.Entry)
		if i < 0 {
			return out, errNoEntry
		}
		e := s.data.Entries[i]
		out.Data = &Entry{e.ID, e.Title, e.Username, e.Password, e.URL, e.Folder, e.Notes, e.Updated}
		return out, nil
	case "save":
		id, err := save(next, r.Data)
		if err != nil {
			return out, err
		}
		out, err = s.prepare(s.store, next)
		out.Entry = id
		return out, err
	case "delete":
		i := next.Index(r.Entry)
		if i < 0 {
			return out, errNoEntry
		}
		next.Entries = slices.Delete(next.Entries, i, i+1)
	case "import":
		res, err := importer.ParseCSV(bytes.NewReader(r.CSV))
		if err != nil {
			return out, err
		}
		added, dup, warnings := importer.Merge(next, res.Entries)
		warnings = append(res.Warnings, warnings...)
		if n := len(warnings) - maxWarnings; n > 0 {
			warnings = append(warnings[:maxWarnings], i18n.T("и ещё предупреждений: {0}", n))
		}
		if added == 0 {
			return Response{Dup: dup, Warnings: warnings}, nil // записывать нечего
		}
		out, err = s.prepare(s.store, next)
		out.Added, out.Dup, out.Warnings = added, dup, warnings
		return out, err
	}
	return s.prepare(s.store, next)
}

func (s *Session) prepare(store *vault.Store, data *vault.Data) (out Response, err error) {
	if s.Path != "" {
		if err := store.Save(data); err != nil {
			return out, i18n.Error("не сохранено: {0}", err)
		}
		s.data = data
		return out, nil
	}
	s.rollback()
	out.File, err = store.Encrypt(data)
	if err == nil {
		s.nextStore, s.nextData = store, data
	}
	return out, err
}

func (s *Session) rollback() {
	if s.nextStore != s.store {
		s.nextStore.Close()
	}
	s.nextStore, s.nextData = nil, nil
}

// save добавляет или меняет запись и возвращает её ID.
func save(d *vault.Data, in *Entry) (string, error) {
	if in == nil || strings.TrimSpace(in.Title) == "" {
		return "", i18n.Error("укажите название")
	}
	now := time.Now()
	i := len(d.Entries)
	if in.ID == "" {
		d.Entries = append(d.Entries, vault.Entry{ID: vault.NewID(), Created: now})
	} else if i = d.Index(in.ID); i < 0 {
		return "", errNoEntry
	} else if !d.Entries[i].Updated.Equal(in.Updated) {
		return "", i18n.Error("эту запись тем временем изменили в другом окне. Откройте её заново")
	}
	e := &d.Entries[i]
	e.Title, e.Username, e.Password = strings.TrimSpace(in.Title), strings.TrimSpace(in.Username), in.Password
	e.URL, e.Folder, e.Notes = strings.TrimSpace(in.URL), strings.TrimSpace(in.Folder), in.Notes
	e.Updated = now
	return e.ID, nil
}
