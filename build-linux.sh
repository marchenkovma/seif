#!/usr/bin/env bash
# Собирает программы и пакеты для Linux в dist/linux: .deb, .rpm и .tar.gz.
# Использование: ./build-linux.sh [версия] [архитектуры]. Сначала нужен ./build-ext.sh.
set -euo pipefail
cd "$(dirname "$0")"
[ -x "$HOME/.local/go/bin/go" ] && export PATH="$HOME/.local/go/bin:$PATH"
export VERSION="${1:-$(cat VERSION)}"
archs="${2:-amd64 arm64}"
nfpm=github.com/goreleaser/nfpm/v2/cmd/nfpm@v2.49.2
root=dist/linux
rm -rf "$root"
mkdir -p "$root/work"
go run ./tools/notices -os linux -o "$root/work/THIRD-PARTY-NOTICES.txt"

for ARCH in $archs; do
  export ARCH OUT="$root/work/$ARCH/seif"
  mkdir -p "$OUT"
  for p in "seif ." "seif-window ./cmd/seifwindow"; do
    GOOS=linux GOARCH=$ARCH CGO_ENABLED=0 \
      go build -trimpath -ldflags "-s -w -X main.version=$VERSION" -o "$OUT/${p% *}" "${p#* }"
  done
  cp LICENSE "$root/work/THIRD-PARTY-NOTICES.txt" assets/seif-256.png "$OUT/"
  cp -r dist/chrome/extension "$OUT/"
  sed 's#"path": "[^"]*"#"path": "/usr/lib/seif/seif"#' packaging/windows/by.seif.host.json > "$OUT/by.seif.host.json"
  sed "s#\${OUT}#$OUT#" packaging/nfpm.yaml > "$root/work/nfpm.yaml"
  for kind in deb rpm; do go run "$nfpm" package -f "$root/work/nfpm.yaml" -p $kind -t "$root/seif-$VERSION-linux-$ARCH.$kind"; done
  rm "$OUT/by.seif.host.json" # из архива Chrome подключают кнопкой в «Настройках»
  tar -C "$root/work/$ARCH" --owner=0 --group=0 -czf "$root/seif-$VERSION-linux-$ARCH.tar.gz" seif
done
rm -rf "$root/work"
ls -l "$root"
