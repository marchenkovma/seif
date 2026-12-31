// Package gen генерирует случайные пароли.
package gen

import (
	"crypto/rand"
	"math"
	"math/big"
	"strings"
)

// Charset — символы для паролей. Убраны похожие друг на друга I, l, 1, O, o, 0,
// чтобы пароль можно было прочитать с экрана и набрать вручную.
const Charset = "ABCDEFGHJKLMNPQRSTUVWXYZ" + "abcdefghijkmnpqrstuvwxyz" + "23456789" + "!#$%&*+-=?@^_"

// DefaultLength — длина пароля по умолчанию.
const DefaultLength = 20

// Password возвращает случайный пароль длины n, в котором есть хотя бы одна
// заглавная, строчная буква, цифра и спецсимвол (многие системы этого требуют).
func Password(n int) (string, error) {
	if n < 4 {
		n = 4
	}
	max := big.NewInt(int64(len(Charset)))
	buf := make([]byte, n)
	for {
		for i := range buf {
			v, err := rand.Int(rand.Reader, max)
			if err != nil {
				return "", err
			}
			buf[i] = Charset[v.Int64()]
		}
		if hasAllClasses(string(buf)) {
			return string(buf), nil
		}
	}
}

// Bits — примерная стойкость пароля длины n из Charset в битах.
func Bits(n int) int {
	return int(float64(n) * math.Log2(float64(len(Charset))))
}

func hasAllClasses(s string) bool {
	return strings.ContainsAny(s, "ABCDEFGHJKLMNPQRSTUVWXYZ") &&
		strings.ContainsAny(s, "abcdefghijkmnpqrstuvwxyz") &&
		strings.ContainsAny(s, "23456789") &&
		strings.ContainsAny(s, "!#$%&*+-=?@^_")
}
