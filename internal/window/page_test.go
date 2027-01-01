package window

import (
	"os"
	"strings"
	"testing"

	"seif/internal/i18n"
)

func TestPage(t *testing.T) {
	i18n.Use(os.Getenv("SEIF_PAGE_LANG")) // пусто — русский
	p := Page("1.2.3", "test-key", true)
	if strings.Contains(p, "{{") || strings.Contains(p, "src=") || !strings.Contains(p, "1.2.3") || !strings.Contains(p, "test-key") {
		t.Fatal("страница собрана неверно или ссылается наружу")
	}
	if strings.Contains(js, "</script") || strings.Contains(js, "innerHTML") || strings.Contains(html, " style=") {
		t.Fatal("скрипт или разметка нарушают правила страницы")
	}
	// Для проверки страницы в браузере: SEIF_PAGE=файл go test ./internal/window
	if out := os.Getenv("SEIF_PAGE"); out != "" {
		if err := os.WriteFile(out, []byte(p), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestWebAddress(t *testing.T) {
	for raw, want := range map[string]string{
		"github.com": "https://github.com", " http://nas:5000/x ": "http://nas:5000/x", "https://a.by/?q=1&b=2": "https://a.by/?q=1&b=2",
		"": "", "file:///etc/passwd": "", "javascript:alert(1)": "", "ms-settings://x": "", "https://": "", "https://a@evil.by": "", "-x": "https://-x",
	} {
		if got, ok := webAddress(raw); got != want || ok != (want != "") {
			t.Errorf("webAddress(%q) = %q, %t", raw, got, ok)
		}
	}
}
