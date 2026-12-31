package tui

import (
	"slices"
	"strings"
	"unicode"

	tea "github.com/charmbracelet/bubbletea"
)

// normalizeKey отбрасывает управляющие символы из обычного ввода.
// Стандартный ввод Bubble Tea в Windows передаёт одиночный Ctrl, Alt или Win
// как символ с кодом 0; без этой проверки он попадал бы в поиск и в поля
// формы. Собственный ввод Сейфа (internal/coninput) такого не делает,
// проверка оставлена на случай другого способа ввода.
func normalizeKey(k tea.KeyMsg) (tea.KeyMsg, bool) {
	if k.Type != tea.KeyRunes {
		return k, true
	}
	runes := slices.DeleteFunc(slices.Clone(k.Runes), unicode.IsControl)
	if len(runes) == 0 {
		return k, false
	}
	k.Runes = runes
	return k, true
}

// cleanText убирает управляющие символы (в том числе невидимый символ
// с кодом 0, который могли занести прежние версии), кроме переноса строки
// и табуляции: они бывают в заметках, перенесённых из CSV.
func cleanText(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return -1
		}
		return r
	}, s)
}
