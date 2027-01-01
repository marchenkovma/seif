// Команда genlocales добавляет переводы в собранное расширение: i18n.js для
// страниц и _locales для названия и описания в Chrome.
//
//	go run ./tools/genlocales -variant native -o dist/variant-b/extension
package main

import (
	"encoding/json"
	"flag"
	"log"
	"os"
	"path/filepath"
	"strings"

	"seif/internal/i18n"
)

// Название и описание, которые видны в Chrome и в магазине.
var manifest = map[string][2]string{
	"native": {
		"app.full_name",
		"manifest.native.description",
	},
	"standalone": {
		"manifest.standalone.name",
		"manifest.standalone.description",
	},
}

// Подпись сочетания клавиш в chrome://extensions/shortcuts.
const shortcut = "fill.shortcut_name"

// Подбор языка повторяет i18n.Match.
const choose = `
const ui = (globalThis.chrome?.i18n?.getUILanguage?.() ?? navigator.language).toLowerCase().split('-')[0];
const lang = Object.keys(catalogs).find((c) => c.toLowerCase().split('-')[0] === ui)
  ?? (['be', 'kk', 'ky'].includes(ui) ? 'ru' : 'en');
dictionary = catalogs[lang];
if (globalThis.document) localize(lang, dictionary);

export { lang, t };
`

func main() {
	variant := flag.String("variant", "native", "native или standalone")
	out := flag.String("o", "", "папка собранного расширения")
	flag.Parse()
	names, ok := manifest[*variant]
	if !ok || *out == "" {
		log.Fatal("укажите -variant и -o")
	}

	// В расширение попадают только строки, которые есть в его файлах.
	var used strings.Builder
	for _, pattern := range []string{"*.js", "*.html"} {
		paths, err := filepath.Glob(filepath.Join(*out, pattern))
		check(err)
		for _, p := range paths {
			if filepath.Base(p) == "i18n.js" {
				continue
			}
			text, err := os.ReadFile(p)
			check(err)
			used.Write(text)
		}
	}

	catalogs := map[string]map[string]string{}
	for _, l := range i18n.Languages {
		all := i18n.Catalog(l.Code)
		words := map[string]string{}
		for key, text := range all {
			if strings.Contains(used.String(), key) {
				words[key] = text
			}
		}
		catalogs[l.Code] = words

		message := func(key string) map[string]string { return map[string]string{"message": all[key]} }
		dir := filepath.Join(*out, "_locales", strings.ReplaceAll(l.Code, "-", "_"))
		check(os.MkdirAll(dir, 0o755))
		messages := map[string]any{"name": message(names[0]), "description": message(names[1])}
		if *variant == "native" {
			messages["fill"] = message(shortcut)
		}
		write(filepath.Join(dir, "messages.json"), marshal(messages))
	}
	write(filepath.Join(*out, "i18n.js"), i18n.Script+"\nconst catalogs = "+marshal(catalogs)+";\n"+choose)
}

func marshal(v any) string {
	text, err := json.MarshalIndent(v, "", " ")
	check(err)
	return string(text)
}

func write(path, text string) { check(os.WriteFile(path, []byte(text), 0o644)) }

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
