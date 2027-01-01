package nativehost

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// Идентификатор расширения Chrome вычисляет из поля key. Если он разойдётся
// с Origin, программа перестанет отвечать расширению.
func TestOriginMatchesManifestKey(t *testing.T) {
	raw, err := os.ReadFile("../../extension/manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	var m struct{ Key string }
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	key, err := base64.StdEncoding.DecodeString(m.Key)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(key)
	var id strings.Builder
	for _, b := range sum[:16] {
		id.WriteByte('a' + b>>4)
		id.WriteByte('a' + b&15)
	}
	want := "chrome-extension://" + id.String() + "/"
	if Origin != want {
		t.Errorf("Origin = %s, по ключу %s", Origin, want)
	}
	host, err := os.ReadFile("../../packaging/windows/by.seif.host.json")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(host), want) {
		t.Errorf("в by.seif.host.json нет %s", want)
	}
}
