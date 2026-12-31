package vault

import (
	"bytes"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// Быстрые параметры, чтобы тесты не ждали Argon2id с 64 МиБ.
var fast = KDFParams{Time: 1, MemoryKiB: 8 * 1024, Threads: 1}

func newVault(t *testing.T, master string) (string, *Store, *Data) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.seif")
	s, d, err := Create(path, []byte(master), fast)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	t.Cleanup(s.Close)
	return path, s, d
}

func TestRoundTrip(t *testing.T) {
	path, s, d := newVault(t, "правильный пароль")
	d.Entries = append(d.Entries, Entry{ID: NewID(), Title: "Jira", Username: "m.ivanov", Password: "kR7#vQ2m!pL9", URL: "jira.example.by"})
	if err := s.Save(d); err != nil {
		t.Fatalf("Save: %v", err)
	}

	s2, d2, err := Open(path, []byte("правильный пароль"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer s2.Close()
	if len(d2.Entries) != 1 || d2.Entries[0].Password != "kR7#vQ2m!pL9" || d2.Entries[0].Title != "Jira" {
		t.Fatalf("после открытия записи не совпадают: %+v", d2.Entries)
	}
}

func TestPasswordNotInFile(t *testing.T) {
	path, s, d := newVault(t, "мастер")
	d.Entries = append(d.Entries, Entry{ID: NewID(), Title: "ОченьЗаметноеНазвание", Password: "ОченьЗаметныйПароль"})
	if err := s.Save(d); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(path)
	for _, s := range []string{"ОченьЗаметноеНазвание", "ОченьЗаметныйПароль", "entries"} {
		if bytes.Contains(raw, []byte(s)) {
			t.Fatalf("в файле открытым текстом лежит %q", s)
		}
	}
}

func TestWrongPassword(t *testing.T) {
	path, _, _ := newVault(t, "правильный")
	_, _, err := Open(path, []byte("неправильный"))
	if !errors.Is(err, ErrWrongPassword) {
		t.Fatalf("ожидали ErrWrongPassword, получили %v", err)
	}
}

func TestTamperDetected(t *testing.T) {
	path, s, d := newVault(t, "мастер")
	d.Entries = append(d.Entries, Entry{ID: NewID(), Title: "x", Password: "y"})
	if err := s.Save(d); err != nil {
		t.Fatal(err)
	}
	orig, _ := os.ReadFile(path)

	// Позиции: поток Argon2 (в заголовке), соль, nonce, шифротекст, тег.
	cases := map[string]int{
		"threads":    13,
		"salt":       14,
		"nonce":      headerLen - 1,
		"ciphertext": headerLen + 1,
		"tag":        len(orig) - 1,
	}
	for name, pos := range cases {
		t.Run(name, func(t *testing.T) {
			raw := bytes.Clone(orig)
			raw[pos] ^= 0x01
			if err := os.WriteFile(path, raw, 0o600); err != nil {
				t.Fatal(err)
			}
			if _, _, err := Open(path, []byte("мастер")); err == nil {
				t.Fatalf("изменение байта %d (%s) не обнаружено", pos, name)
			}
		})
	}
}

func TestHugeKDFParamsRejected(t *testing.T) {
	path, _, _ := newVault(t, "мастер")
	raw, _ := os.ReadFile(path)
	binary.BigEndian.PutUint32(raw[9:], 64*1024*1024) // 64 ГиБ памяти
	os.WriteFile(path, raw, 0o600)
	_, _, err := Open(path, []byte("мастер"))
	if err == nil || errors.Is(err, ErrWrongPassword) {
		t.Fatalf("ожидали отказ из-за параметров Argon2id, получили %v", err)
	}
}

func TestNotVault(t *testing.T) {
	path := filepath.Join(t.TempDir(), "notes.txt")
	os.WriteFile(path, []byte("jira: m.ivanov / пароль123\n"), 0o600)
	if _, _, err := Open(path, []byte("x")); !errors.Is(err, ErrNotVault) {
		t.Fatalf("ожидали ErrNotVault, получили %v", err)
	}
}

func TestCreateRefusesExisting(t *testing.T) {
	path, _, _ := newVault(t, "мастер")
	if _, _, err := Create(path, []byte("другой"), fast); !errors.Is(err, ErrExists) {
		t.Fatalf("ожидали ErrExists, получили %v", err)
	}
}

func TestBackupKeepsPreviousVersion(t *testing.T) {
	path, s, d := newVault(t, "мастер")
	d.Entries = append(d.Entries, Entry{ID: NewID(), Title: "первая"})
	s.Save(d)
	d.Entries = append(d.Entries, Entry{ID: NewID(), Title: "вторая"})
	s.Save(d)

	_, bak, err := Open(path+".bak", []byte("мастер"))
	if err != nil {
		t.Fatalf("резервная копия не открывается: %v", err)
	}
	if len(bak.Entries) != 1 || bak.Entries[0].Title != "первая" {
		t.Fatalf("в .bak должна быть предыдущая версия, а там %+v", bak.Entries)
	}
	matches, _ := filepath.Glob(path + ".tmp*")
	if len(matches) != 0 {
		t.Fatalf("остались временные файлы: %v", matches)
	}
}

func TestNonceChangesOnEverySave(t *testing.T) {
	path, s, d := newVault(t, "мастер")
	a, _ := os.ReadFile(path)
	s.Save(d)
	b, _ := os.ReadFile(path)
	if bytes.Equal(a[headerLen-nonceLen:headerLen], b[headerLen-nonceLen:headerLen]) {
		t.Fatal("nonce повторился при пересохранении")
	}
}

func TestChangeMaster(t *testing.T) {
	path, s, d := newVault(t, "старый")
	d.Entries = append(d.Entries, Entry{ID: NewID(), Title: "x", Password: "y"})
	old := DefaultKDF
	DefaultKDF = fast
	defer func() { DefaultKDF = old }()

	if err := s.ChangeMaster([]byte("новый"), d); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Open(path, []byte("старый")); !errors.Is(err, ErrWrongPassword) {
		t.Fatalf("старый пароль всё ещё подходит: %v", err)
	}
	_, d2, err := Open(path, []byte("новый"))
	if err != nil || len(d2.Entries) != 1 {
		t.Fatalf("новый пароль не подходит: %v", err)
	}
}

func TestClosedStoreCannotSave(t *testing.T) {
	_, s, d := newVault(t, "мастер")
	s.Close()
	if err := s.Save(d); !errors.Is(err, ErrClosed) {
		t.Fatalf("ожидали ErrClosed, получили %v", err)
	}
}

func TestSearch(t *testing.T) {
	d := &Data{Entries: []Entry{
		{Title: "srv-db01 · PostgreSQL", Username: "postgres", Folder: "Серверы"},
		{Title: "Jira", Username: "m.ivanov", URL: "jira.example.by", Folder: "Веб"},
		{Title: "srv-app02 · SSH", Username: "admin", Folder: "Серверы"},
		{Title: "Почта Exchange", Username: "m.ivanov@example.by", Folder: "Почта"},
	}}
	titles := func(idx []int) []string {
		var out []string
		for _, i := range idx {
			out = append(out, d.Entries[i].Title)
		}
		return out
	}
	tests := []struct {
		q    string
		want []string
	}{
		{"", []string{"Jira", "srv-app02 · SSH", "srv-db01 · PostgreSQL", "Почта Exchange"}},
		{"srv", []string{"srv-app02 · SSH", "srv-db01 · PostgreSQL"}},
		{"СЕРВЕРЫ ssh", []string{"srv-app02 · SSH"}},
		{"ivanov", []string{"Jira", "Почта Exchange"}},
		{"почта", []string{"Почта Exchange"}},
		{"нет такого", nil},
	}
	for _, tt := range tests {
		got := titles(d.Search(tt.q))
		if len(got) != len(tt.want) {
			t.Fatalf("Search(%q) = %v, ожидали %v", tt.q, got, tt.want)
		}
		for i := range got {
			if got[i] != tt.want[i] {
				t.Fatalf("Search(%q) = %v, ожидали %v", tt.q, got, tt.want)
			}
		}
	}
}

func TestDefaultPath(t *testing.T) {
	exe, data := t.TempDir(), t.TempDir()
	if got := defaultPath(exe, data); got != filepath.Join(data, fileName) {
		t.Fatalf("установленная программа должна держать базу в папке данных, а не %s", got)
	}
	if got := defaultPath(exe, ""); got != filepath.Join(exe, fileName) {
		t.Fatalf("без папки данных база должна быть рядом, а не %s", got)
	}
	for _, name := range []string{"portable", fileName} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o600); err != nil {
			t.Fatal(err)
		}
		if got := defaultPath(dir, data); got != filepath.Join(dir, fileName) {
			t.Fatalf("рядом лежит %s, но выбран путь %s", name, got)
		}
	}
}

func TestCreateMakesFolder(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Seif", fileName)
	s, _, err := Create(path, []byte("длинный мастер пароль"), KDFParams{Time: 1, MemoryKiB: 8 * 1024, Threads: 1})
	if err != nil {
		t.Fatal(err)
	}
	s.Close()
	if !Exists(path) {
		t.Fatal("база не создана")
	}
}
