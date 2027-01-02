#!/usr/bin/env bash
# Проверяет образ для macOS на машине автосборки: копирует программу
# в «Программы», запускает и подключает Chrome.
# Использование: packaging/test-mac.sh версия [папка снимков]
set -euo pipefail
cd "$(dirname "$0")/.."
version="$1" shots="${2:-shots}"
[ -n "${CI:-}" ] || { echo "Только для автосборки" >&2; exit 1; }
mkdir -p "$shots"; shots="$(cd "$shots" && pwd)"
ok() { echo "ok  $*"; }

export SEIF_SHOT="sleep 1; /usr/sbin/screencapture -x '$shots'/window-\$0.png"
go run ./tests/window

volume="$(mktemp -d)"
hdiutil attach -quiet -nobrowse -mountpoint "$volume" "dist/mac/Seif-$version-macos.dmg"
[ -f "$volume/Chrome extension/manifest.json" ]
cp -R "$volume/Seif.app" /Applications/
hdiutil detach -quiet "$volume"
app=/Applications/Seif.app/Contents/MacOS
codesign --verify --deep --strict /Applications/Seif.app; ok "подпись цела"
[ "$(lipo -archs "$app/seif-window" | tr ' ' '\n' | sort | xargs)" = "arm64 x86_64" ]; ok "Apple Silicon и Intel"
[ "$("$app/seif" version)" = "seif $version" ]; ok "версия $version"
if arch -x86_64 /usr/bin/true 2>/dev/null; then
  [ "$(arch -x86_64 "$app/seif" version)" = "seif $version" ]; ok "версия для Intel запускается"
fi

cat > "$shots/../name.swift" <<'S'
import Foundation
print(FileManager.default.displayName(atPath: "/Applications/Seif.app"))
S
for l in ru en; do
  name="$(swift "$shots/../name.swift" -AppleLanguages "($l)")"; name="${name%.app}"
  echo "имя для языка $l: $name"
  case "$l" in ru) [ "$name" = "Сейф" ] ;; *) [ "$name" = "Seif" ] ;; esac
done
rm "$shots/../name.swift"; ok "имя в Finder на языке системы"

open -a /Applications/Seif.app
sleep 8
pgrep -f "$app/seif-window" >/dev/null; { screencapture -x "$shots/installed.png" || echo "снимок не получился"; }; ok "программа открывается из «Программ»"
pkill -INT -f "$app/seif-window"; sleep 2
! pgrep -f "$app/seif-window" >/dev/null; ok "и закрывается"
