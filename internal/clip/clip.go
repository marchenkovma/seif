// Package clip кладёт текст в буфер обмена и потом убирает его,
// только если пользователь за это время не скопировал что-то своё.
package clip

// Token — отметка о том, что именно мы положили в буфер.
type Token struct {
	seq  uint32 // Windows: номер изменения буфера
	hash [32]byte
	set  bool
}

// Valid сообщает, что отметка получена от успешного Set.
func (t Token) Valid() bool { return t.set }
