package bridge

import (
	"net/url"
	"strings"
)

// Match сообщает, можно ли заполнить запись на открытой странице.
//
// Имя узла должно совпасть целиком (кроме «www.»): поддомены не подходят,
// потому что на одном домене часто живут чужие сайты. Если в записи указан
// порт, он тоже должен совпасть. Запись с https:// не заполняется на http://.
func Match(entryURL, tabURL string) bool {
	entryURL = strings.TrimSpace(entryURL)
	if entryURL == "" {
		return false
	}
	if !strings.Contains(entryURL, "://") {
		entryURL = "//" + entryURL
	}
	e, err := url.Parse(entryURL)
	if err != nil {
		return false
	}
	t, err := url.Parse(tabURL)
	if err != nil || (t.Scheme != "http" && t.Scheme != "https") {
		return false
	}
	if e.Scheme != "" && e.Scheme != "http" && e.Scheme != "https" {
		return false
	}
	if e.Scheme == "https" && t.Scheme != "https" {
		return false
	}
	if host(e) == "" || host(e) != host(t) {
		return false
	}
	return e.Port() == "" || e.Port() == port(t)
}

func host(u *url.URL) string {
	h := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	return strings.TrimPrefix(h, "www.")
}

func port(u *url.URL) string {
	switch {
	case u.Port() != "":
		return u.Port()
	case u.Scheme == "https":
		return "443"
	}
	return "80"
}
