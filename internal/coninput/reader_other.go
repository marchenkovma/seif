//go:build !windows

package coninput

import (
	"errors"

	tea "github.com/charmbracelet/bubbletea"
)

// Reader нужен только в Windows: в других системах ввод читает сам Bubble Tea.
type Reader struct{}

// Open в других системах всегда возвращает ошибку.
func Open() (*Reader, error) { return nil, errors.New("Windows only") }

// Start ничего не делает.
func (r *Reader) Start(func(tea.Msg)) {}

// Close ничего не делает.
func (r *Reader) Close() {}
