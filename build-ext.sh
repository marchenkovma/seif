#!/usr/bin/env bash
# Собирает оба варианта расширения Chrome:
#   dist/variant-a  автономное расширение (ядро в WebAssembly)
#   dist/variant-b  расширение + seif.exe (Native Messaging)
# Использование: ./build-ext.sh [версия]. Проверки и тесты запускает build.sh.
set -euo pipefail
cd "$(dirname "$0")"
[ -x "$HOME/.local/go/bin/go" ] && export PATH="$HOME/.local/go/bin:$PATH"
version="${1:-$(cat VERSION)}"
a=dist/variant-a b=dist/variant-b
# Только папки расширений: рядом с seif.exe может лежать notes.dat.
rm -rf "$a/extension" "$b/extension"
mkdir -p "$a/extension" "$b/extension"

for v in "$a:standalone" "$b:native"; do
  out="${v%%:*}/extension"
  cp extension/common/* "extension/${v##*:}"/* "$out/"
  for n in 16 32 256; do cp "assets/seif-$n.png" "$out/icon$n.png"; done
done
cp extension/native-install/* "$b/"
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" "$a/extension/"

# В исходных manifest.json версия условная: настоящая записана в файле VERSION.
sed -i "s/\"version\": \"0.0.0\"/\"version\": \"$version\"/" "$a/extension/manifest.json" "$b/extension/manifest.json"

go run ./tools/genlocales -variant standalone -o "$a/extension"
go run ./tools/genlocales -variant native -o "$b/extension"
# С этой меткой seif.exe держит базу рядом с собой (см. vault.DefaultPath).
: > "$b/portable"

go run ./tools/genres -version "$version"
GOOS=js GOARCH=wasm go build -trimpath -ldflags "-s -w" -o "$a/extension/seif.wasm" ./cmd/seifwasm &
wasm=$!
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 \
  go build -trimpath -ldflags "-s -w -X main.version=$version" -o "$b/seif.exe" .
wait "$wasm"
ls -l "$a/extension/seif.wasm" "$b/seif.exe"
