package vault

import (
	"bytes"
	"os"
	"testing"
	"time"
)

// Любой мусор вместо файла базы: программа не падает и не соглашается
// на параметры, при которых ключ считался бы часами.
func FuzzHeader(f *testing.F) {
	s, d, err := New([]byte("fuzz master pass"), fast)
	if err != nil {
		f.Fatal(err)
	}
	good, err := s.Encrypt(d)
	if err != nil {
		f.Fatal(err)
	}
	f.Add(good)
	f.Add([]byte(magic))
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, raw []byte) {
		p, salt, nonce, err := parseHeader(raw)
		if err != nil {
			return
		}
		if p.validate() != nil {
			t.Fatalf("приняты недопустимые параметры: %+v", p)
		}
		if again := (&Store{params: p, salt: salt}).header(nonce); !bytes.Equal(again, raw[:headerLen]) {
			t.Fatal("заголовок прочитан не так, как записан")
		}
	})
}

// Настоящая база, в которой изменили байт, обрезали конец или дописали лишнее,
// не расшифровывается даже верным ключом.
func FuzzTamper(f *testing.F) {
	s, d, err := New([]byte("fuzz master pass"), fast)
	if err != nil {
		f.Fatal(err)
	}
	d.Entries = append(d.Entries, Entry{ID: "a", Title: "GitHub", Password: "secret"})
	good, err := s.Encrypt(d)
	if err != nil {
		f.Fatal(err)
	}
	f.Add(uint16(0), byte(1), uint16(0), []byte{})
	f.Add(uint16(headerLen), byte(0x80), uint16(0), []byte{})
	f.Add(uint16(0), byte(0), uint16(1), []byte{})
	f.Add(uint16(0), byte(0), uint16(0), []byte{0})
	f.Fuzz(func(t *testing.T, pos uint16, xor byte, cut uint16, extra []byte) {
		raw := bytes.Clone(good)
		raw[int(pos)%len(raw)] ^= xor
		raw = append(raw[:len(raw)-int(cut)%len(raw)], extra...)
		_, _, nonce, err := parseHeader(raw)
		if err != nil {
			return
		}
		got, err := decrypt(raw, nonce, s.key)
		if bytes.Equal(raw, good) {
			if err != nil {
				t.Fatal("целый файл не открылся")
			}
			return
		}
		if err == nil || got != nil {
			t.Fatal("изменённый файл открылся")
		}
	})
}

// Формат сверяется с отдельной программой на Python (tests/security/format.py):
// Сейф открывает её файл, она — файл Сейфа.
func TestFormatMatchesPython(t *testing.T) {
	s, d, err := Open("testdata/python.dat", []byte("пароль для Python 1"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if s.params != DefaultKDF || len(d.Entries) != 1 || d.Entries[0].Title != "Из Python" || d.Entries[0].Password != "p№1 \"ok\"" {
		t.Fatalf("%+v %+v", s.params, d.Entries)
	}
	out := os.Getenv("SEIF_FORMAT_OUT")
	if out == "" {
		return
	}
	n, data, err := Create(out, []byte("пароль для Go 1"), DefaultKDF)
	if err != nil {
		t.Fatal(err)
	}
	defer n.Close()
	now := time.Now()
	data.Entries = append(data.Entries, Entry{ID: NewID(), Title: "Из Go", Password: "g№2 \"ok\"", Created: now, Updated: now})
	if err := n.Save(data); err != nil {
		t.Fatal(err)
	}
}
