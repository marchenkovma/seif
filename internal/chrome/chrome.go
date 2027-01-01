// Package chrome сообщает Google Chrome и Chromium, где лежит программа seif.
// В Windows это делает установщик.
package chrome

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"seif/internal/i18n"
	"seif/internal/nativehost"
)

const name = "by.seif.host"

// Connect подключает браузеры текущего пользователя к программе seif, которая
// лежит рядом с запущенной, и возвращает её путь.
func Connect() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if exe, err = filepath.EvalSymlinks(exe); err != nil {
		return "", err
	}
	// macOS запускает программу с образа диска или из «Загрузок» по временному
	// пути: после перезапуска его уже не будет.
	if runtime.GOOS == "darwin" && (strings.HasPrefix(exe, "/Volumes/") || strings.Contains(exe, "/AppTranslocation/")) {
		return "", i18n.Error("chrome.error.move_app")
	}
	config, err := os.UserConfigDir() // ~/.config или ~/Library/Application Support
	if err != nil {
		return "", err
	}
	host := filepath.Join(filepath.Dir(exe), "seif")
	return host, connect(host, config, runtime.GOOS)
}

func connect(host, config, goos string) error {
	if _, err := os.Stat(host); err != nil {
		return err
	}
	text, err := json.MarshalIndent(map[string]any{
		"name": name, "description": "Seif", "path": host, "type": "stdio",
		"allowed_origins": []string{nativehost.Origin},
	}, "", "  ")
	if err != nil {
		return err
	}
	var browsers []string
	switch goos {
	case "linux":
		browsers = []string{"google-chrome", "chromium"}
	case "darwin":
		browsers = []string{filepath.Join("Google", "Chrome"), "Chromium"}
	default:
		return errors.ErrUnsupported
	}
	for i, b := range browsers {
		dir := filepath.Join(config, b)
		if _, err := os.Stat(dir); err != nil && i > 0 { // Chromium не установлен
			continue
		}
		dir = filepath.Join(dir, "NativeMessagingHosts")
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, name+".json"), append(text, '\n'), 0o600); err != nil {
			return err
		}
	}
	return nil
}
