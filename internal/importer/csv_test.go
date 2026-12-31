package importer

import (
	"errors"
	"strings"
	"testing"

	"golang.org/x/text/encoding/charmap"

	"seif/internal/i18n"
	"seif/internal/vault"
)

func TestChromeExport(t *testing.T) {
	in := "name,url,username,password,note\n" +
		"jira.example.by,https://jira.example.by/login,m.ivanov,\"kR7#v,Q2m\",\n" +
		"\n"
	res, err := ParseCSV(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Entries) != 1 {
		t.Fatalf("ожидали 1 запись, получили %d", len(res.Entries))
	}
	e := res.Entries[0]
	if e.Title != "jira.example.by" || e.Username != "m.ivanov" || e.Password != "kR7#v,Q2m" || e.URL != "https://jira.example.by/login" {
		t.Fatalf("неверно прочитано: %+v", e)
	}
	if e.ID == "" || e.Created.IsZero() {
		t.Fatal("у записи нет ID или даты создания")
	}
}

func TestRussianSemicolonWithBOM(t *testing.T) {
	in := "\xEF\xBB\xBFПапка;Название;Логин;Пароль;Адрес;Заметки\n" +
		"Серверы;srv-db01;postgres;Bm3$Lw7;10.0.12.21;только из подсети\n" +
		";;;;;\n" +
		"Сеть;;admin;Jt4@Vr8;10.0.0.1;\n"
	res, err := ParseCSV(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Entries) != 2 {
		t.Fatalf("ожидали 2 записи, получили %d: %+v", len(res.Entries), res.Entries)
	}
	if e := res.Entries[0]; e.Folder != "Серверы" || e.Title != "srv-db01" || e.Notes != "только из подсети" {
		t.Fatalf("неверно прочитано: %+v", e)
	}
	if e := res.Entries[1]; e.Title != "10.0.0.1" {
		t.Fatalf("для записи без названия ожидали название из адреса, получили %q", e.Title)
	}
	if len(res.Warnings) != 1 {
		t.Fatalf("ожидали одно предупреждение, получили %v", res.Warnings)
	}
}

func TestWindows1251(t *testing.T) {
	utf := "Название;Логин;Пароль\n1С Бухгалтерия;ИвановМ;тополь-сани\n"
	cp, err := charmap.Windows1251.NewEncoder().String(utf)
	if err != nil {
		t.Fatal(err)
	}
	res, err := ParseCSV(strings.NewReader(cp))
	if err != nil {
		t.Fatal(err)
	}
	if e := res.Entries[0]; e.Title != "1С Бухгалтерия" || e.Username != "ИвановМ" || e.Password != "тополь-сани" {
		t.Fatalf("кодировка Windows-1251 прочитана неверно: %+v", e)
	}
}

func TestKeePassExport(t *testing.T) {
	in := "\"Group\",\"Title\",\"Username\",\"Password\",\"URL\",\"Notes\"\n" +
		"\"Root/Веб\",\"GitLab\",\"m.ivanov\",\"Hq4@Yt8s\",\"gitlab.example.by\",\"\"\n"
	res, err := ParseCSV(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	if e := res.Entries[0]; e.Folder != "Root/Веб" || e.Title != "GitLab" || e.Password != "Hq4@Yt8s" {
		t.Fatalf("экспорт KeePass прочитан неверно: %+v", e)
	}
}

func TestNoHeader(t *testing.T) {
	in := "jira;m.ivanov;Qwerty123\n"
	if _, err := ParseCSV(strings.NewReader(in)); !errors.Is(err, ErrNoPasswordColumn) {
		t.Fatalf("ожидали ErrNoPasswordColumn, получили %v", err)
	}
}

// Полный набор колонок, как его пишет KeePassXC.
func TestKeePassXCExport(t *testing.T) {
	in := `"Group","Title","Username","Password","URL","Notes","TOTP","Icon","Last Modified","Created"
"Root/Почта","Почта","ivanov"," a""b;c,d\e ","https://mail.example.by","строка 1
строка 2","otpauth://totp/x?secret=ABC","0","2026-01-02T03:04:05Z","2025-01-02T03:04:05Z"
"Root","Wi-Fi","","p2","","","","0","2026-01-02T03:04:05Z","2025-01-02T03:04:05Z"
`
	res, err := ParseCSV(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Entries) != 2 {
		t.Fatalf("%+v", res.Entries)
	}
	e := res.Entries[0]
	if e.Folder != "Root/Почта" || e.Password != ` a"b;c,d\e ` || e.Notes != "строка 1\nстрока 2" || e.URL != "https://mail.example.by" {
		t.Fatalf("%+v", e)
	}
	w := strings.Join(res.Warnings, "\n")
	if len(res.Warnings) != 2 || !strings.Contains(w, "TOTP") || !strings.Contains(w, "пробел") || strings.Contains(w, "ABC") {
		t.Fatalf("%q", res.Warnings)
	}
}

func TestMergeWarnsAboutOtherPassword(t *testing.T) {
	d := &vault.Data{Entries: []vault.Entry{{Title: "A", Username: "u", Password: "1"}, {Title: "B", Password: "2"}}}
	added, dup, warnings := Merge(d, []vault.Entry{{Title: "a", Username: "U", Password: "другой"}, {Title: "B", Password: "2"}, {Title: "C"}})
	if added != 1 || dup != 2 || len(warnings) != 1 || strings.Contains(warnings[0], "другой»") || d.Entries[0].Password != "1" {
		t.Fatalf("%d %d %q", added, dup, warnings)
	}
}

// Excel сохраняет CSV в кодировке Windows, своей для каждого языка.
func TestLegacyEncodingFollowsLanguage(t *testing.T) {
	defer i18n.Use(i18n.Source)
	for lang, title := range map[string]string{"de": "Müller", "pl": "Żółw", "ja": "銀行", "zh-CN": "银行", "uk": "Їжак"} {
		i18n.Use(lang)
		raw, err := legacyEncoding(lang).NewEncoder().String("title;password\n" + title + ";x\n")
		if err != nil {
			t.Fatal(err)
		}
		res, err := ParseCSV(strings.NewReader(raw))
		if err != nil || res.Entries[0].Title != title {
			t.Errorf("%s: прочитано %+v, %v", lang, res, err)
		}
	}
}
