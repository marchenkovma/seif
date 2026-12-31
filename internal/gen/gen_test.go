package gen

import (
	"strings"
	"testing"
)

func TestPassword(t *testing.T) {
	seen := map[string]bool{}
	for range 200 {
		p, err := Password(DefaultLength)
		if err != nil {
			t.Fatal(err)
		}
		if len(p) != DefaultLength {
			t.Fatalf("длина %d, ожидали %d", len(p), DefaultLength)
		}
		for _, c := range p {
			if !strings.ContainsRune(Charset, c) {
				t.Fatalf("символ %q не из набора", c)
			}
		}
		if !hasAllClasses(p) {
			t.Fatalf("в пароле %q не все классы символов", p)
		}
		if seen[p] {
			t.Fatalf("пароль повторился: %q", p)
		}
		seen[p] = true
	}
}

func TestNoAmbiguousChars(t *testing.T) {
	for _, c := range "Il1O0o" {
		if strings.ContainsRune(Charset, c) {
			t.Fatalf("в наборе есть похожий символ %q", c)
		}
	}
}

func TestBits(t *testing.T) {
	if b := Bits(DefaultLength); b < 120 {
		t.Fatalf("стойкость пароля по умолчанию %d бит, ожидали не меньше 120", b)
	}
}
