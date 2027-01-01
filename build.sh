#!/usr/bin/env bash
# Проверяет код, запускает тесты и собирает dist/seif.exe для 64-битной Windows.
# Использование: ./build.sh [версия]
set -euo pipefail
cd "$(dirname "$0")"

if ! command -v go >/dev/null && [ -x "$HOME/.local/go/bin/go" ]; then
  export PATH="$HOME/.local/go/bin:$PATH"
fi

version="${1:-$(cat VERSION)}"

echo "→ gofmt"
unformatted=$(gofmt -l .)
if [ -n "$unformatted" ]; then
  echo "Не отформатированы: $unformatted" >&2
  exit 1
fi

echo "→ go vet (Linux, Windows и macOS)"
go vet ./...
GOOS=windows GOARCH=amd64 go vet ./...
GOOS=darwin go vet ./...

echo "→ тесты"
go test ./...

echo "→ значок и ресурсы Windows"
go run ./tools/genres -version "$version"

echo "→ сборка dist/seif.exe (версия $version)"
mkdir -p dist
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 \
  go build -trimpath -ldflags "-s -w -X main.version=$version" -o dist/seif.exe .

ls -l dist/seif.exe
sha256sum dist/seif.exe | tee dist/seif.exe.sha256
