// Package importer читает пароли из CSV-файла, чтобы перенести их в базу.
//
// Первая строка — заголовок. Названия колонок можно писать по-русски или
// по-английски, порядок любой. Подходят и экспорт из Chrome
// (name,url,username,password,note), и экспорт из KeePass/KeePassXC
// (Group,Title,Username,Password,URL,Notes). Разделитель (запятая, точка
// с запятой или табуляция) определяется сам. Файл не в UTF-8 читается
// в кодировке, в которой его сохраняет Excel на языке интерфейса.
package importer

import (
	"bytes"
	"encoding/csv"
	"errors"
	"io"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/encoding/simplifiedchinese"

	"seif/internal/i18n"
	"seif/internal/vault"
)

// Колонки и их возможные названия в заголовке.
var aliases = map[string][]string{
	"title":    {"title", "name", "название", "наименование", "запись", "система"},
	"username": {"username", "user", "login", "user name", "логин", "пользователь", "имя пользователя"},
	"password": {"password", "pass", "пароль"},
	"url":      {"url", "address", "site", "web site", "адрес", "сайт", "ссылка"},
	"folder":   {"folder", "group", "папка", "группа", "раздел"},
	"totp":     {"totp"},
	"notes":    {"notes", "note", "comment", "comments", "заметки", "заметка", "примечание", "комментарий"},
}

// ErrNoPasswordColumn — в заголовке не нашлось колонки с паролем.
var ErrNoPasswordColumn = i18n.Error("в первой строке не найдена колонка «пароль»; первая строка должна быть заголовком, например: название;логин;пароль;адрес;папка;заметки")

// Result — что получилось прочитать.
type Result struct {
	Entries  []vault.Entry
	Warnings []string
}

// ParseCSV читает записи из CSV.
func ParseCSV(r io.Reader) (*Result, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	raw = bytes.TrimPrefix(raw, []byte("\xEF\xBB\xBF"))
	if !utf8.Valid(raw) {
		raw, err = legacyEncoding(i18n.Lang()).NewDecoder().Bytes(raw)
		if err != nil {
			return nil, i18n.Error("не удалось определить кодировку файла: {0}", err)
		}
	}

	cr := csv.NewReader(bytes.NewReader(raw))
	cr.Comma = detectDelimiter(raw)
	cr.FieldsPerRecord = -1
	cr.LazyQuotes = true

	header, err := cr.Read()
	if err != nil {
		if errors.Is(err, io.EOF) {
			return nil, i18n.Error("файл пустой")
		}
		return nil, err
	}
	cols := mapColumns(header)
	if _, ok := cols["password"]; !ok {
		return nil, ErrNoPasswordColumn
	}

	res := &Result{}
	now := time.Now()
	line := 1
	for {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		line++
		if err != nil {
			return nil, i18n.Error("строка {0}: {1}", line, err)
		}
		get := func(col string) string {
			i, ok := cols[col]
			if !ok || i >= len(rec) {
				return ""
			}
			return strings.TrimSpace(rec[i])
		}
		// Пароль переносится как есть: пробелы по краям могут быть его частью.
		password := ""
		if i := cols["password"]; i < len(rec) && strings.TrimSpace(rec[i]) != "" {
			password = rec[i]
		}
		e := vault.Entry{
			Title:    get("title"),
			Username: get("username"),
			Password: password,
			URL:      get("url"),
			Folder:   get("folder"),
			Notes:    get("notes"),
		}
		if e.Title == "" && e.Username == "" && e.Password == "" && e.URL == "" && e.Notes == "" {
			continue // пустая строка
		}
		if e.Title == "" {
			e.Title = firstNonEmpty(e.URL, e.Username, i18n.T("Без названия (строка {0})", line))
			res.Warnings = append(res.Warnings, i18n.T("строка {0}: нет названия, взято «{1}»", line, e.Title))
		}
		if e.Password == "" {
			res.Warnings = append(res.Warnings, i18n.T("строка {0} («{1}»): пустой пароль", line, e.Title))
		}
		if strings.TrimSpace(e.Password) != e.Password {
			res.Warnings = append(res.Warnings, i18n.T("строка {0} («{1}»): в начале или в конце пароля пробел", line, e.Title))
		}
		if get("totp") != "" {
			res.Warnings = append(res.Warnings, i18n.T("строка {0} («{1}»): одноразовые коды (TOTP) не переносятся, оставьте их в прежней программе", line, e.Title))
		}
		e.ID = vault.NewID()
		e.Created, e.Updated = now, now
		res.Entries = append(res.Entries, e)
	}
	return res, nil
}

// legacyEncoding — кодировка Windows для языка.
func legacyEncoding(lang string) encoding.Encoding {
	switch lang {
	case "ru", "uk":
		return charmap.Windows1251
	case "pl":
		return charmap.Windows1250
	case "zh-CN":
		return simplifiedchinese.GBK
	case "ja":
		return japanese.ShiftJIS
	}
	return charmap.Windows1252
}

// detectDelimiter выбирает разделитель, которого больше всего в первой строке.
func detectDelimiter(raw []byte) rune {
	first, _, _ := bytes.Cut(raw, []byte("\n"))
	best, bestN := ',', -1
	for _, d := range []rune{',', ';', '\t'} {
		if n := bytes.Count(first, []byte(string(d))); n > bestN {
			best, bestN = d, n
		}
	}
	return best
}

func mapColumns(header []string) map[string]int {
	cols := map[string]int{}
	for i, h := range header {
		h = strings.ToLower(strings.TrimSpace(h))
		for col, names := range aliases {
			if _, taken := cols[col]; taken {
				continue
			}
			for _, n := range names {
				if h == n {
					cols[col] = i
				}
			}
		}
	}
	return cols
}

func firstNonEmpty(s ...string) string {
	for _, v := range s {
		if v != "" {
			return v
		}
	}
	return ""
}

// Key — признак дубликата: одинаковые название, логин и адрес.
func Key(e vault.Entry) string {
	return strings.ToLower(e.Title) + "\x00" + strings.ToLower(e.Username) + "\x00" + strings.ToLower(e.URL)
}

// Merge добавляет в базу записи, которых в ней ещё нет (см. Key).
// Существующие не меняет, но предупреждает, если у них другой пароль.
func Merge(d *vault.Data, entries []vault.Entry) (added, dup int, warnings []string) {
	seen := map[string]string{} // ключ → пароль
	for _, e := range d.Entries {
		seen[Key(e)] = e.Password
	}
	for _, e := range entries {
		k := Key(e)
		if old, ok := seen[k]; ok {
			dup++
			if old != e.Password {
				warnings = append(warnings, i18n.T("«{0}» ({1}): запись уже есть, но пароль в ней другой; оставлен прежний", e.Title, e.Username))
			}
			continue
		}
		seen[k] = e.Password
		d.Entries = append(d.Entries, e)
		added++
	}
	return added, dup, warnings
}
