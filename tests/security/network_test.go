// Package security проверяет обещания, которые даёт описание Сейфа.
package security

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// В программах нет кода, который умеет соединяться с сетью: ни HTTP, ни TLS,
// ни самого пакета net. В Windows net нужен пакету golang.org/x/sys/windows
// ради типов, поэтому там проверяются только HTTP и TLS, а сам Сейф
// и остальные библиотеки net не подключают.
func TestNoNetworkCode(t *testing.T) {
	for _, goos := range []string{"linux", "windows", "darwin"} {
		for _, program := range []string{"seif", "seif/cmd/seifwindow"} {
			cmd := exec.Command("go", "list", "-deps", "-f", "{{.ImportPath}}|{{join .Imports \" \"}}", program)
			cmd.Env = append(os.Environ(), "GOOS="+goos, "GOARCH=amd64", "CGO_ENABLED=0")
			out, err := cmd.Output()
			if err != nil {
				t.Fatal(goos, program, err)
			}
			for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
				name, imports, _ := strings.Cut(line, "|")
				for _, i := range strings.Fields(imports) {
					allowed := goos == "windows" && name == "golang.org/x/sys/windows"
					if i == "net" && !allowed || i == "net/http" || i == "crypto/tls" || strings.HasPrefix(i, "golang.org/x/net/") {
						t.Errorf("%s, %s: пакет %s подключает %s", goos, program, name, i)
					}
				}
			}
		}
	}
}
