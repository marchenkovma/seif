package vault

import (
	"crypto/rand"
	"encoding/hex"
	"sort"
	"strings"
	"time"
	"unicode"
)

// Entry — одна запись: логин и пароль от системы.
type Entry struct {
	ID       string    `json:"id"`
	Title    string    `json:"title"`
	Username string    `json:"username"`
	Password string    `json:"password"`
	URL      string    `json:"url"`
	Folder   string    `json:"folder"`
	Notes    string    `json:"notes"`
	Created  time.Time `json:"created"`
	Updated  time.Time `json:"updated"`
}

// Data — всё содержимое базы, которое шифруется.
type Data struct {
	Entries []Entry `json:"entries"`
}

// NewID возвращает случайный идентификатор записи.
func NewID() string {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		panic("random number generator: " + err.Error())
	}
	return hex.EncodeToString(b)
}

// Index возвращает позицию записи с этим ID или -1.
func (d *Data) Index(id string) int {
	for i := range d.Entries {
		if d.Entries[i].ID == id {
			return i
		}
	}
	return -1
}

// Words разбивает поисковую строку на слова в нижнем регистре.
func Words(query string) []string {
	return strings.Fields(lower(query))
}

// Search возвращает индексы записей, в которых встречаются все слова
// запроса (в названии, логине, адресе, папке или заметках),
// отсортированные по названию.
func (d *Data) Search(query string) []int {
	words := Words(query)
	var out []int
	for i, e := range d.Entries {
		hay := lower(strings.Join([]string{e.Title, e.Username, e.URL, e.Folder, e.Notes}, "\n"))
		ok := true
		for _, w := range words {
			if !strings.Contains(hay, w) {
				ok = false
				break
			}
		}
		if ok {
			out = append(out, i)
		}
	}
	sort.SliceStable(out, func(a, b int) bool {
		return lower(d.Entries[out[a]].Title) < lower(d.Entries[out[b]].Title)
	})
	return out
}

// lower переводит строку в нижний регистр посимвольно, не меняя число символов,
// чтобы позиции совпадений в исходной и «нижней» строке совпадали.
func lower(s string) string {
	r := []rune(s)
	for i := range r {
		r[i] = unicode.ToLower(r[i])
	}
	return string(r)
}
