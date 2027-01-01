package chrome

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"seif/internal/nativehost"
)

func TestConnect(t *testing.T) {
	dir := t.TempDir()
	host, config := filepath.Join(dir, "seif"), filepath.Join(dir, "config")
	if connect(host, config, "linux") == nil {
		t.Fatal("подключена программа, которой нет")
	}
	if err := os.WriteFile(host, nil, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := connect(host, config, "linux"); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(config, "google-chrome", "NativeMessagingHosts", "by.seif.host.json"))
	if err != nil {
		t.Fatal(err)
	}
	var m struct {
		Name, Path, Type string
		Origins          []string `json:"allowed_origins"`
	}
	if err := json.Unmarshal(raw, &m); err != nil || m.Name != name || m.Path != host || m.Type != "stdio" || len(m.Origins) != 1 || m.Origins[0] != nativehost.Origin {
		t.Fatalf("неверное описание: %s", raw)
	}
	if _, err := os.Stat(filepath.Join(config, "chromium")); err == nil {
		t.Fatal("создана папка браузера, которого нет")
	}
	if err := os.MkdirAll(filepath.Join(config, "Chromium"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := connect(host, config, "darwin"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(config, "Chromium", "NativeMessagingHosts", "by.seif.host.json")); err != nil {
		t.Fatal(err)
	}
}
