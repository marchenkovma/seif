#!/usr/bin/env bash
# Готовит файлы выпуска в dist/release:
#   app/                       то, что упаковывает установщик (installer/seif.iss)
#   Seif-<версия>-portable.zip  папка без установки, база хранится в ней же
#   seif-extension-<версия>.zip расширение Chrome, работающее через программу
# Использование: ./package.sh [версия]. Сам установщик собирается только в Windows.
set -euo pipefail
cd "$(dirname "$0")"
[ -x "$HOME/.local/go/bin/go" ] && export PATH="$HOME/.local/go/bin:$PATH"
version="${1:-$(cat VERSION)}"
root="$PWD" out="$PWD/dist/release"
./build-window.sh "$version"
./build-ext.sh "$version"

rm -rf "$out"
mkdir -p "$out/app"
cp dist/window/{seif-window.exe,WebView2Loader.dll} "$out/app/"
cp dist/variant-b/{seif.exe,by.seif.host.json} "$out/app/"
cp -r dist/variant-b/extension "$out/app/"
sed 's/$/\r/' LICENSE > "$out/app/LICENSE.txt"
go run ./tools/notices -o "$out/app/THIRD-PARTY-NOTICES.txt"

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
cp -r "$out/app" "$tmp/Seif"
cp dist/variant-b/{install.cmd,uninstall.cmd} "$tmp/Seif/"
: > "$tmp/Seif/portable"
cp -r "$out/app/extension" "$tmp/seif-extension"
cd "$tmp"
python3 -I -m zipfile -c "$out/Seif-$version-portable.zip" Seif
python3 -I -m zipfile -c "$out/seif-extension-$version.zip" seif-extension
cd "$root"
ls -l "$out" "$out/app"
