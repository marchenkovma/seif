// Команда notices собирает лицензии библиотек, которые попадают в программы
// для Windows, Linux или macOS. Их тексты нужно передавать вместе с готовой сборкой.
//
//	go run ./tools/notices -o THIRD-PARTY-NOTICES.txt
package main

import (
	"bytes"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// Библиотеки без файла лицензии: в README указана только MIT и автор.
var missing = map[string]string{
	"github.com/mattn/go-localereader": "MIT License\n\nCopyright (c) Yasuhiro Matsumoto\n\n" + mit,
}

const mit = `Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
`

var goos string

func main() {
	out := flag.String("o", "THIRD-PARTY-NOTICES.txt", "куда записать лицензии")
	flag.StringVar(&goos, "os", "windows", "windows, linux или darwin")
	flag.Parse()

	var b bytes.Buffer
	b.WriteString("Seif includes the following third-party software.\n")
	add := func(name, text string) {
		fmt.Fprintf(&b, "\n%s\n%s\n\n%s\n", strings.Repeat("=", 78), name, strings.TrimSpace(text))
	}

	goroot := strings.TrimSpace(run("env", "GOROOT"))
	add("Go standard library and runtime", read(filepath.Join(goroot, "LICENSE")))

	list := strings.Split(strings.TrimSpace(run("list", "-deps", "-f",
		"{{with .Module}}{{if not .Main}}{{.Path}}\t{{.Version}}\t{{.Dir}}{{end}}{{end}}", ".", "./cmd/seifwindow")), "\n")
	slices.Sort(list)
	for _, line := range slices.Compact(list) {
		f := strings.Split(line, "\t")
		if len(f) != 3 {
			continue
		}
		var texts []string
		for _, pattern := range []string{"LICENSE*", "COPYING*", "NOTICE*", "PATENTS*"} {
			paths, err := filepath.Glob(filepath.Join(f[2], pattern))
			check(err)
			for _, p := range paths {
				texts = append(texts, strings.TrimSpace(read(p)))
			}
		}
		if len(texts) == 0 {
			text, ok := missing[f[0]]
			if !ok {
				log.Fatalf("%s: нет файла лицензии", f[0])
			}
			texts = append(texts, text)
		}
		add(f[0]+" "+f[1], strings.Join(texts, "\n\n"))
		if f[0] == "github.com/jchv/go-webview2" {
			add("Microsoft Edge WebView2 Loader (WebView2Loader.dll)",
				read(filepath.Join(f[2], "webviewloader", "sdk", "LICENSE.txt")))
		}
	}
	text := strings.ReplaceAll(b.String(), "\r\n", "\n")
	if goos == "windows" { // Блокнот в старых Windows понимает только CRLF
		text = strings.ReplaceAll(text, "\n", "\r\n")
	}
	check(os.WriteFile(*out, []byte(text), 0o644))
}

func run(args ...string) string {
	cmd := exec.Command("go", args...)
	cmd.Env = append(os.Environ(), "GOOS="+goos, "GOARCH=amd64", "CGO_ENABLED=0")
	cmd.Stderr = os.Stderr
	text, err := cmd.Output()
	check(err)
	return string(text)
}

func read(path string) string {
	text, err := os.ReadFile(path)
	check(err)
	return string(text)
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
