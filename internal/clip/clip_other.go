//go:build !windows

package clip

import (
	"bytes"
	"crypto/sha256"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"seif/internal/i18n"
)

// В Linux и macOS используются системные утилиты. Основная платформа
// программы — Windows; этот вариант нужен для проверки на других системах.

type tool struct{ set, get []string }

func tools() []tool {
	if runtime.GOOS == "darwin" {
		return []tool{{[]string{"pbcopy"}, []string{"pbpaste"}}}
	}
	var t []tool
	if os.Getenv("WAYLAND_DISPLAY") != "" {
		t = append(t, tool{[]string{"wl-copy"}, []string{"wl-paste", "--no-newline"}})
	}
	return append(t,
		tool{[]string{"xclip", "-selection", "clipboard"}, []string{"xclip", "-selection", "clipboard", "-o"}},
		tool{[]string{"xsel", "--clipboard", "--input"}, []string{"xsel", "--clipboard", "--output"}},
	)
}

func find() (tool, error) {
	for _, t := range tools() {
		if _, err := exec.LookPath(t.set[0]); err == nil {
			return t, nil
		}
	}
	return tool{}, i18n.Error("буфер обмена недоступен: нужна утилита wl-copy, xclip или xsel")
}

// Set кладёт текст в буфер обмена.
func Set(text string) (Token, error) {
	t, err := find()
	if err != nil {
		return Token{}, err
	}
	cmd := exec.Command(t.set[0], t.set[1:]...)
	cmd.Stdin = strings.NewReader(text)
	if err := cmd.Run(); err != nil {
		return Token{}, err
	}
	return Token{hash: sha256.Sum256([]byte(text)), set: true}, nil
}

// ClearIf очищает буфер, если в нём всё ещё то, что положил Set.
func ClearIf(tk Token) error {
	if !tk.set {
		return nil
	}
	t, err := find()
	if err != nil {
		return err
	}
	out, err := exec.Command(t.get[0], t.get[1:]...).Output()
	if err != nil {
		return err
	}
	h := sha256.Sum256(out)
	if !bytes.Equal(h[:], tk.hash[:]) {
		return nil
	}
	cmd := exec.Command(t.set[0], t.set[1:]...)
	cmd.Stdin = strings.NewReader("")
	return cmd.Run()
}
