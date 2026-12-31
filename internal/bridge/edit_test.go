package bridge

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"seif/internal/vault"
)

const master = "верный пароль"

func open(t *testing.T) *Session {
	t.Helper()
	s := session(t)
	must(t, s, Request{Op: "unlock", Password: master})
	return s
}

func must(t *testing.T, s *Session, r Request) Response {
	t.Helper()
	out := s.Handle(r)
	if out.Error != "" {
		t.Fatalf("%s: %s", r.Op, out.Error)
	}
	return out
}

// saved расшифровывает файл, который ядро попросило записать.
func saved(t *testing.T, file []byte) *vault.Data {
	t.Helper()
	_, d, err := vault.OpenBytes(file, []byte(master))
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestSaveCommitRollback(t *testing.T) {
	s := open(t)
	out := must(t, s, Request{Op: "save", Data: &Entry{Title: " Новая ", Password: " p ", Notes: "n"}})
	if d := saved(t, out.File); len(d.Entries) != 3 || d.Entries[2].Title != "Новая" || d.Entries[2].Password != " p " || d.Entries[2].ID == "" || d.Entries[2].Created.IsZero() {
		t.Fatalf("%+v", d)
	}
	must(t, s, Request{Op: "rollback"})
	if n := must(t, s, Request{Op: "list"}).Total; n != 2 {
		t.Fatalf("после отмены записей %d", n)
	}
	if s.Handle(Request{Op: "commit"}).Error == "" {
		t.Fatal("commit после rollback")
	}

	e := must(t, s, Request{Op: "get", Entry: "a"}).Data
	if e.Password != "secret-1" || e.Notes != "note-1" {
		t.Fatalf("%+v", e)
	}
	e.Password = "changed"
	must(t, s, Request{Op: "save", Data: e})
	if p := must(t, s, Request{Op: "get", Entry: "a"}).Data.Password; p != "secret-1" {
		t.Fatal("изменение видно до записи на диск")
	}
	must(t, s, Request{Op: "commit"})
	if p := must(t, s, Request{Op: "get", Entry: "a"}).Data.Password; p != "changed" {
		t.Fatal("изменение потеряно")
	}

	d := saved(t, must(t, s, Request{Op: "delete", Entry: "a"}).File)
	must(t, s, Request{Op: "commit"})
	if len(d.Entries) != 1 || d.Entries[0].ID != "b" {
		t.Fatalf("%+v", d)
	}
	for _, r := range []Request{{Op: "save"}, {Op: "save", Data: &Entry{Title: " "}}, {Op: "save", Data: &Entry{ID: "нет", Title: "x"}}, {Op: "delete", Entry: "a"}} {
		if s.Handle(r).Error == "" {
			t.Errorf("принято: %+v", r)
		}
	}
}

func TestImport(t *testing.T) {
	s := open(t)
	out := must(t, s, Request{Op: "import", CSV: []byte("название;логин;пароль;адрес\nАльфа;u1;x;a.by\nГамма;u3;p3;g.by\n")})
	if out.Added != 1 || out.Dup != 1 || len(saved(t, out.File).Entries) != 3 {
		t.Fatalf("%+v", out)
	}
	must(t, s, Request{Op: "commit"})
	if out := must(t, s, Request{Op: "import", CSV: []byte("name,username,password,url\nАльфа,u1,x,a.by\n")}); out.File != nil || out.Dup != 1 {
		t.Fatalf("%+v", out)
	}
	if s.Handle(Request{Op: "import", CSV: []byte("a;b\n1;2\n")}).Error == "" {
		t.Fatal("CSV без паролей принят")
	}
}

func TestCreate(t *testing.T) {
	s := &Session{}
	if s.Handle(Request{Op: "create", Password: "короткий"}).Error == "" {
		t.Fatal("короткий пароль принят")
	}
	out := must(t, s, Request{Op: "create", Password: master})
	if out.Unlocked || len(saved(t, out.File).Entries) != 0 {
		t.Fatalf("%+v", out)
	}
	if !must(t, s, Request{Op: "commit"}).Unlocked {
		t.Fatal("новая база не открыта")
	}
	must(t, s, Request{Op: "save", Data: &Entry{Title: "x"}})
	if s.Handle(Request{Op: "lock"}).Unlocked || s.Handle(Request{Op: "commit"}).Error == "" {
		t.Fatal("изменение пережило блокировку")
	}
}

// Две программы работают с одним файлом: seif.exe и расширение.
func TestSharedFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "notes.dat")
	a := &Session{Path: path}
	if r := must(t, a, Request{Op: "status"}); !r.NoVault || r.Path != path {
		t.Fatalf("%+v", r)
	}
	if r := must(t, a, Request{Op: "create", Password: master}); !r.Unlocked || r.File != nil {
		t.Fatalf("%+v", r)
	}
	if a.Handle(Request{Op: "create", Password: master}).Error == "" {
		t.Fatal("существующая база перезаписана")
	}
	b, data, err := vault.Open(path, []byte(master))
	if err != nil {
		t.Fatal(err)
	}
	must(t, a, Request{Op: "save", Data: &Entry{Title: "из браузера"}})

	data.Entries = append(data.Entries, vault.Entry{ID: "x", Title: "из программы"})
	if err := b.Save(data); err != vault.ErrChanged {
		t.Fatalf("чужое изменение затёрто: %v", err)
	}
	data, err = b.Reload()
	if err != nil || data == nil || len(data.Entries) != 1 {
		t.Fatalf("%+v %v", data, err)
	}
	if again, err := b.Reload(); again != nil || err != nil {
		t.Fatal("файл не менялся, а база перечитана")
	}
	data.Entries = append(data.Entries, vault.Entry{ID: "x", Title: "из программы"})
	if err := b.Save(data); err != nil {
		t.Fatal(err)
	}
	if n := must(t, a, Request{Op: "list"}).Total; n != 2 {
		t.Fatalf("браузер не увидел запись программы: %d", n)
	}

	// Одну запись правят в двух местах.
	form := must(t, a, Request{Op: "get", Entry: "x"}).Data
	other := *form
	other.Notes = "первый"
	must(t, a, Request{Op: "save", Data: &other})
	form.Notes = "второй"
	if r := a.Handle(Request{Op: "save", Data: form}); !strings.Contains(r.Error, "в другом окне") {
		t.Fatalf("%+v", r)
	}

	data, _ = b.Reload()
	if err := b.ChangeMaster([]byte("совсем другой пароль"), data); err != nil {
		t.Fatal(err)
	}
	if r := a.Handle(Request{Op: "list"}); r.Error == "" || r.Unlocked {
		t.Fatalf("%+v", r)
	}
}

func TestFolders(t *testing.T) {
	s := open(t)
	for _, f := range []string{"Серверы", "веб", "Серверы"} {
		must(t, s, Request{Op: "save", Data: &Entry{Title: "x", Folder: f}})
		must(t, s, Request{Op: "commit"})
	}
	got := must(t, s, Request{Op: "folders"}).Folders
	want := []Folder{{"веб", 1}, {"Серверы", 2}, {"", 2}}
	if !slices.Equal(got, want) {
		t.Fatalf("%+v", got)
	}
	name, none := "Серверы", ""
	if r := must(t, s, Request{Op: "list", Folder: &name}); r.Total != 2 || !slices.Equal(r.Folders, want) {
		t.Fatalf("%+v", r)
	}
	if r := must(t, s, Request{Op: "list", Folder: &none, Query: "альфа"}); r.Total != 1 {
		t.Fatalf("%+v", r)
	}
}
