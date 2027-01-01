#!/usr/bin/env bash
# Собирает расширение Chrome и seif.exe, через который оно работает: dist/chrome.
# Использование: ./build-ext.sh [версия]. Проверки и тесты запускает build.sh.
set -euo pipefail
cd "$(dirname "$0")"
[ -x "$HOME/.local/go/bin/go" ] && export PATH="$HOME/.local/go/bin:$PATH"
version="${1:-$(cat VERSION)}"
out=dist/chrome
# Только папка расширения: рядом с seif.exe может лежать notes.dat.
rm -rf "$out/extension"
mkdir -p "$out/extension"

cp extension/* "$out/extension/"
for n in 16 32 256; do cp "assets/seif-$n.png" "$out/extension/icon$n.png"; done
cp packaging/windows/* "$out/"

# В исходном manifest.json версия условная: настоящая записана в файле VERSION.
sed -i "s/\"version\": \"0.0.0\"/\"version\": \"$version\"/" "$out/extension/manifest.json"
go run ./tools/genlocales -o "$out/extension"
# С этой меткой seif.exe держит базу рядом с собой (см. vault.DefaultPath).
: > "$out/portable"

go run ./tools/genres -version "$version"
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 \
  go build -trimpath -ldflags "-s -w -X main.version=$version" -o "$out/seif.exe" .
ls -l "$out/seif.exe"
