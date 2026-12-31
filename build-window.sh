#!/usr/bin/env bash
# Собирает Сейф в обычном окне: dist/window/seif-window.exe и WebView2Loader.dll.
# Использование: ./build-window.sh [версия]. Проверки и тесты запускает build.sh.
set -euo pipefail
cd "$(dirname "$0")"
[ -x "$HOME/.local/go/bin/go" ] && export PATH="$HOME/.local/go/bin:$PATH"
version="${1:-$(cat VERSION)}"
out=dist/window
mkdir -p "$out"
go run ./tools/genres -version "$version" -exe seif-window.exe -o cmd/seifwindow/rsrc_windows_amd64.syso
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 \
  go build -trimpath -ldflags "-s -w -H windowsgui -X main.version=$version" -o "$out/seif-window.exe" ./cmd/seifwindow
# Подписанный Microsoft загрузчик из той же версии библиотеки.
install -m 644 "$(go list -m -f '{{.Dir}}' github.com/jchv/go-webview2)/webviewloader/sdk/x64/WebView2Loader.dll" "$out/"
# С этой меткой программа держит базу рядом с собой (см. vault.DefaultPath).
: > "$out/portable"
ls -l "$out"
