package bridge

import (
	"net/url"
	"strings"
	"testing"
)

// Адреса, которыми пытаются выманить пароль от https://bank.example.
func TestPhishingAddresses(t *testing.T) {
	for _, tab := range []string{
		"http://bank.example/",                       // без шифрования
		"https://bank.example.evil.test/",            // настоящее имя — только начало
		"https://evil.test/bank.example",             // в пути
		"https://evil.test/?u=https://bank.example/", // в параметрах
		"https://evil.test/#@bank.example",
		"https://bank.example@evil.test/", // вместо логина
		"https://bank.example:pw@evil.test/",
		"https://login.bank.example/", // поддомен
		"https://bank-example.test/",
		"https://bankexample/",
		"https://xbank.example/",
		"https://bank.examp1e/",         // 1 вместо l
		"https://xn--bnk-7cd.example/",  // кириллическая «а» в записи Punycode
		"https://bаnk.example/",         // она же без Punycode
		"https://www.www.bank.example/", // «www.» отбрасывается один раз
		"https://bank.example%2eevil.test/",
		"data:text/html,https://bank.example/",
		"javascript:location='https://bank.example/'",
		"file://bank.example/index.html",
		"blob:https://bank.example/1",
		"about:blank",
		"chrome-extension://bank.example/",
	} {
		if Match("https://bank.example/login", tab) {
			t.Errorf("пароль достался бы %s", tab)
		}
	}
}

func FuzzMatch(f *testing.F) {
	for _, s := range []string{"https://bank.example/", "https://www.BANK.example.:8443/x", "https://bank.example@evil.test/", "https://evil.test\\@bank.example", "//bank.example"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, tab string) {
		if !Match("https://bank.example", tab) {
			return
		}
		u, err := url.Parse(tab)
		if err != nil || u.Scheme != "https" {
			t.Fatalf("подошёл адрес %q", tab)
		}
		if h := strings.TrimSuffix(strings.ToLower(u.Hostname()), "."); h != "bank.example" && h != "www.bank.example" {
			t.Fatalf("подошёл чужой узел %q: %q", h, tab)
		}
	})
}
