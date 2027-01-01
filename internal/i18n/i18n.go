// Package i18n переводит сообщения Сейфа.
//
// Ключ перевода — сама русская строка, поэтому в коде видно, что увидит
// пользователь. Переводы лежат в locales/*.json и общие для программ, окна
// и расширений. Подстановки пишутся как {0}, {1}: в переводе их порядок
// может быть другим. Полноту переводов проверяет i18n_test.go.
package i18n

import (
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
)

//go:embed locales/*.json
var files embed.FS

// Script — общие для окна и расширений функции перевода страницы.
//
//go:embed i18n.js
var Script string

// Source — язык исходных строк.
const Source = "ru"

// Languages — языки интерфейса: код и название на этом языке.
var Languages = []struct{ Code, Name string }{
	{"en", "English"},
	{"ru", "Русский"},
	{"uk", "Українська"},
	{"de", "Deutsch"},
	{"es", "Español"},
	{"fr", "Français"},
	{"pl", "Polski"},
	{"pt-BR", "Português (Brasil)"},
	{"zh-CN", "简体中文"},
	{"ja", "日本語"},
}

type catalog struct {
	lang string
	text map[string]string
}

// Пока язык не выбран, строки остаются русскими.
var active atomic.Pointer[catalog]

// Match подбирает язык интерфейса к системному: "de_AT.UTF-8" → "de".
// Для неизвестного языка возвращает английский, для пустой строки — "".
func Match(tag string) string {
	tag, _, _ = strings.Cut(tag, ".")
	tag, _, _ = strings.Cut(tag, "@")
	tag = strings.ToLower(strings.ReplaceAll(tag, "_", "-"))
	if tag == "" {
		return ""
	}
	base, _, _ := strings.Cut(tag, "-")
	for _, l := range Languages {
		if b, _, _ := strings.Cut(strings.ToLower(l.Code), "-"); b == base {
			return l.Code
		}
	}
	switch base {
	case "be", "kk", "ky": // перевода нет, но русский понятнее английского
		return Source
	}
	return "en"
}

// choiceFile хранит код языка, который пользователь выбрал в окне.
const choiceFile = "language"

// Save запоминает выбранный язык в папке dir.
func Save(dir, code string) error {
	if !known(code) {
		return fmt.Errorf("unknown language %q", code)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, choiceFile), []byte(code+"\n"), 0o600)
}

func known(code string) bool {
	for _, l := range Languages {
		if l.Code == code {
			return true
		}
	}
	return false
}

// Detect возвращает язык, выбранный в окне (его хранит папка dir), затем
// из SEIF_LANG, затем язык системы. Выбор в окне главнее переменной, иначе
// при заданной SEIF_LANG он забывался бы после перезапуска.
func Detect(dir string) string {
	raw, _ := os.ReadFile(filepath.Join(dir, choiceFile))
	if code := strings.TrimSpace(string(raw)); known(code) {
		return code
	}
	for _, tag := range []string{os.Getenv("SEIF_LANG"), system()} {
		if l := Match(tag); l != "" {
			return l
		}
	}
	return "en"
}

// Use выбирает язык сообщений. Пустая строка ничего не меняет.
func Use(tag string) {
	lang := Match(tag)
	if lang == "" || lang == Lang() {
		return
	}
	active.Store(&catalog{lang, Catalog(lang)})
}

// Lang возвращает код выбранного языка.
func Lang() string {
	if c := active.Load(); c != nil {
		return c.lang
	}
	return Source
}

// Catalog возвращает все переводы на этот язык. Для русского он пустой.
func Catalog(lang string) map[string]string {
	text := map[string]string{}
	if lang == Source {
		return text
	}
	raw, err := files.ReadFile("locales/" + lang + ".json")
	if err == nil {
		err = json.Unmarshal(raw, &text)
	}
	if err != nil {
		panic("i18n: " + err.Error()) // файлы встроены, ошибку поймают тесты
	}
	return text
}

// T переводит строку и подставляет значения вместо {0}, {1}…
func T(source string, args ...any) string {
	text := source
	if c := active.Load(); c != nil {
		if t, ok := c.text[source]; ok {
			text = t
		}
	}
	if len(args) == 0 {
		return text
	}
	pairs := make([]string, 0, 2*len(args))
	for i, a := range args {
		pairs = append(pairs, fmt.Sprintf("{%d}", i), fmt.Sprint(a))
	}
	return strings.NewReplacer(pairs...).Replace(text)
}

// failure переводится, когда её показывают, а не когда создают: язык
// к этому времени уже выбран.
type failure struct {
	source string
	args   []any
}

func (f *failure) Error() string { return T(f.source, f.args...) }

func (f *failure) Unwrap() []error {
	var out []error
	for _, a := range f.args {
		if err, ok := a.(error); ok {
			out = append(out, err)
		}
	}
	return out
}

// Error создаёт ошибку с переводимым текстом. Ошибки среди args видны
// через errors.Is и errors.As.
func Error(source string, args ...any) error { return &failure{source, args} }
