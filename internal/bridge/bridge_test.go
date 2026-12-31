package bridge

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"seif/internal/vault"
)

func TestMatch(t *testing.T) {
	for _, c := range []struct {
		entry, tab string
		want       bool
	}{
		{"jira.example.by", "https://jira.example.by/login?x=1", true},
		{"jira.example.by", "http://jira.example.by/", true},
		{"https://www.example.by/a", "https://example.by/b", true},
		{"JIRA.example.by", "https://jira.example.by/", true},
		{"10.0.0.1:8080", "http://10.0.0.1:8080/", true},
		{"example.by:443", "https://example.by/", true},
		{"10.0.0.1:8080", "http://10.0.0.1:9090/", false},
		{"https://example.by", "http://example.by/", false},
		{"example.by", "https://evil.example.by/", false},
		{"example.by", "https://example.by.evil.com/", false},
		{"example.by", "https://example.by@evil.com/", false},
		{"example.by", "https://evilexample.by/", false},
		{"example.by", "file:///example.by", false},
		{"ftp://example.by", "https://example.by/", false},
		{"", "https://example.by/", false},
		{"example.by", "", false},
	} {
		if got := Match(c.entry, c.tab); got != c.want {
			t.Errorf("Match(%q, %q) = %v", c.entry, c.tab, got)
		}
	}
}

func session(t *testing.T) *Session {
	t.Helper()
	path := filepath.Join(t.TempDir(), "notes.dat")
	s, d, err := vault.Create(path, []byte("верный пароль"), vault.KDFParams{Time: 1, MemoryKiB: 8 * 1024, Threads: 1})
	if err != nil {
		t.Fatal(err)
	}
	d.Entries = []vault.Entry{
		{ID: "a", Title: "Альфа", Username: "u1", Password: "secret-1", URL: "a.by", Notes: "note-1"},
		{ID: "b", Title: "Бета", Username: "u2", Password: "secret-2", URL: "b.by"},
	}
	if err := s.Save(d); err != nil {
		t.Fatal(err)
	}
	return &Session{Load: func() ([]byte, error) { return os.ReadFile(path) }}
}

func TestSession(t *testing.T) {
	s := session(t)
	if r := s.Handle(Request{Op: "list"}); r.Error == "" {
		t.Fatal("заблокированная база отдала список")
	}
	if r := s.Handle(Request{Op: "unlock", Password: "не тот"}); r.Error == "" || r.Unlocked {
		t.Fatalf("неверный пароль принят: %+v", r)
	}
	if r := s.Handle(Request{ID: 7, Op: "unlock", Password: "верный пароль"}); r.Error != "" || !r.Unlocked || r.ID != 7 {
		t.Fatalf("%+v", r)
	}
	r := s.Handle(Request{Op: "list", TabURL: "https://b.by/"})
	if len(r.Items) != 2 || r.Items[0].ID != "b" || !r.Items[0].Match || r.Items[1].Match {
		t.Fatalf("%+v", r)
	}
	raw, _ := json.Marshal(r)
	if strings.Contains(string(raw), "secret") || strings.Contains(string(raw), "note-1") {
		t.Fatalf("секрет в списке: %s", raw)
	}
	if r := s.Handle(Request{Op: "fill", Entry: "a", TabURL: "https://b.by/"}); r.Error == "" || r.Password != "" {
		t.Fatalf("пароль отдан чужому сайту: %+v", r)
	}
	if r := s.Handle(Request{Op: "fill", Entry: "b", TabURL: "https://b.by/"}); r.Password != "secret-2" {
		t.Fatalf("%+v", r)
	}
	if r := s.Handle(Request{Op: "copy", Entry: "a", Field: "password"}); r.Value != "secret-1" {
		t.Fatalf("%+v", r)
	}
	s.Copy = func(string) error { return nil }
	if r := s.Handle(Request{Op: "copy", Entry: "a", Field: "password"}); !r.Copied || r.Value != "" {
		t.Fatalf("пароль ушёл в расширение: %+v", r)
	}
	if r := s.Handle(Request{Op: "lock"}); r.Unlocked {
		t.Fatal("не заблокировалась")
	}
}

func TestIdleLock(t *testing.T) {
	s := session(t)
	s.LockAfter = time.Minute
	s.Handle(Request{Op: "unlock", Password: "верный пароль"})
	s.LockIfIdle(time.Now().Add(30 * time.Second))
	if !s.Handle(Request{Op: "status"}).Unlocked {
		t.Fatal("заблокировалась раньше времени")
	}
	s.LockIfIdle(time.Now().Add(2 * time.Minute))
	if s.Handle(Request{Op: "status"}).Unlocked {
		t.Fatal("не заблокировалась")
	}
}
