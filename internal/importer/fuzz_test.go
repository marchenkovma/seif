package importer

import (
	"bytes"
	"testing"

	"seif/internal/vault"
)

// Любой файл вместо CSV: импорт не падает, а прочитанные записи пригодны.
func FuzzParseCSV(f *testing.F) {
	f.Add([]byte("name,url,username,password,note\nA,a.by,u,p,n\n"))
	f.Add([]byte("название;пароль\r\n\"а;б\";\"в\"\"г\"\r\n"))
	f.Add([]byte("password\t\xff\xfe\n\x00"))
	f.Fuzz(func(t *testing.T, raw []byte) {
		r, err := ParseCSV(bytes.NewReader(raw))
		if err != nil {
			return
		}
		for _, e := range r.Entries {
			if e.ID == "" || e.Title == "" {
				t.Fatalf("запись без имени: %+v", e)
			}
		}
		d := &vault.Data{}
		added, dup, _ := Merge(d, r.Entries)
		if added+dup != len(r.Entries) || added != len(d.Entries) {
			t.Fatalf("потеряны записи: %d + %d из %d", added, dup, len(r.Entries))
		}
	})
}
