// Package i18n переводит сообщения Сейфа.
//
// В коде стоят ключи вида "settings.title", а тексты на всех языках, включая
// русский, лежат в locales/*.json. Они общие для программ, окна и расширения.
// Подстановки пишутся как {0}, {1}: в переводе их порядок может быть другим.
// Полноту переводов проверяет i18n_test.go.
package i18n

import (
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
)

//go:embed locales/*.json
var files embed.FS

// Script — общие для окна и расширения функции перевода страницы.
//
//go:embed i18n.js
var Script string

// Source — основной язык: на нём пишут новые тексты, с ним тесты сверяют
// переводы, и он действует, пока не выбран другой.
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

var active atomic.Pointer[catalog]

var fallback = sync.OnceValue(func() *catalog { return &catalog{Source, Catalog(Source)} })

func current() *catalog {
	if c := active.Load(); c != nil {
		return c
	}
	return fallback()
}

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
func Lang() string { return current().lang }

// Catalog возвращает все тексты на этом языке.
func Catalog(lang string) map[string]string {
	text := map[string]string{}
	raw, err := files.ReadFile("locales/" + lang + ".json")
	if err == nil {
		err = json.Unmarshal(raw, &text)
	}
	if err != nil {
		panic("i18n: " + err.Error()) // файлы встроены, ошибку поймают тесты
	}
	return text
}

// T возвращает текст по ключу и подставляет значения вместо {0}, {1}…
func T(key string, args ...any) string {
	text, ok := current().text[key]
	if !ok {
		text = key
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
	key  string
	args []any
}

func (f *failure) Error() string { return T(f.key, f.args...) }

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
func Error(key string, args ...any) error { return &failure{key, args} }
