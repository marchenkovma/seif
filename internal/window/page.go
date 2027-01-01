// Package window — страница, которую показывает окно Сейфа (cmd/seifwindow).
package window

import (
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"

	"seif/internal/i18n"
)

var (
	//go:embed ui/index.html
	html string
	//go:embed ui/app.css
	css string
	//go:embed ui/app.js
	js string
)

// Page собирает страницу целиком. Политика CSP разрешает только эти стили
// и скрипт и запрещает странице любые обращения к сети.
//
// key — одноразовый ключ, который страница прикладывает к каждому запросу:
// другая страница, если окно вдруг её откроет, доступа к базе не получит.
//
// chrome — показать в «Настройках» подключение Chrome.
func Page(version, key string, chrome bool) string {
	words, _ := json.Marshal(i18n.Catalog(i18n.Lang())) // <, > и & экранируются
	var langs strings.Builder
	for _, l := range i18n.Languages {
		selected := ""
		if l.Code == i18n.Lang() {
			selected = " selected"
		}
		fmt.Fprintf(&langs, `<option value="%s" lang="%[1]s"%s>%s</option>`, l.Code, selected, l.Name)
	}
	hidden := " hidden"
	if chrome {
		hidden = ""
	}
	js := i18n.Script + js
	policy := "default-src 'none'; form-action 'none'; base-uri 'none'; style-src " + hash(css) + "; script-src " + hash(js)
	return strings.NewReplacer("{{CSP}}", policy, "{{CSS}}", css, "{{JS}}", js, "{{VERSION}}", version, "{{KEY}}", key, "{{CHROME}}", hidden,
		"{{LANG}}", i18n.Lang(), "{{LANGS}}", langs.String(), "{{WORDS}}", string(words)).Replace(html)
}

func hash(text string) string {
	sum := sha256.Sum256([]byte(text))
	return "'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"
}
