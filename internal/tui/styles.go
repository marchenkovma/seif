package tui

import "github.com/charmbracelet/lipgloss"

// Цвета как в прототипе; для светлой темы терминала — более тёмные варианты.
var (
	cAcc  = lipgloss.AdaptiveColor{Light: "#1C7553", Dark: "#78D6AA"}
	cDim  = lipgloss.AdaptiveColor{Light: "#5E6B63", Dark: "#76847B"}
	cFg   = lipgloss.AdaptiveColor{Light: "#18201B", Dark: "#D3DCD5"}
	cHi   = lipgloss.AdaptiveColor{Light: "#0B110D", Dark: "#F2F7F3"}
	cSel  = lipgloss.AdaptiveColor{Light: "#CFE8DC", Dark: "#1D3B2E"}
	cWarn = lipgloss.AdaptiveColor{Light: "#8A5A00", Dark: "#E3B450"}
	cErr  = lipgloss.AdaptiveColor{Light: "#B3261E", Dark: "#EF8A80"}
	cLine = lipgloss.AdaptiveColor{Light: "#C9D1CA", Dark: "#2A3530"}
)

var (
	sAcc   = lipgloss.NewStyle().Foreground(cAcc)
	sBrand = lipgloss.NewStyle().Foreground(cAcc).Bold(true)
	sDim   = lipgloss.NewStyle().Foreground(cDim)
	sFg    = lipgloss.NewStyle().Foreground(cFg)
	sHi    = lipgloss.NewStyle().Foreground(cHi)
	sWarn  = lipgloss.NewStyle().Foreground(cWarn)
	sErr   = lipgloss.NewStyle().Foreground(cErr)
	sMark  = lipgloss.NewStyle().Foreground(cWarn).Underline(true)
	sSel   = lipgloss.NewStyle().Foreground(cHi).Background(cSel)
	sKey   = lipgloss.NewStyle().Foreground(cFg).Background(cLine)
	sBox   = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(cLine).Padding(0, 1)
)

func kindStyle(k statusKind) lipgloss.Style {
	switch k {
	case kindOK:
		return sAcc
	case kindWarn:
		return sWarn
	case kindErr:
		return sErr
	}
	return sDim
}
