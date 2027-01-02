#!/usr/bin/env bash
# Собирает Seif.app для Apple Silicon и Intel и образ диска в dist/mac.
# Запускать в macOS: нужны lipo, iconutil, codesign и hdiutil.
# Использование: ./build-mac.sh [версия]. Сначала нужна папка dist/chrome/extension.
set -euo pipefail
cd "$(dirname "$0")"
version="${1:-$(cat VERSION)}"
root=dist/mac app=dist/mac/image/Seif.app
rm -rf "$root"
mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources" "$root/seif.iconset"

for p in "seif ." "seif-window ./cmd/seifwindow"; do
  name="${p% *}"
  for arch in arm64 amd64; do
    GOOS=darwin GOARCH=$arch CGO_ENABLED=0 \
      go build -trimpath -ldflags "-s -w -X main.version=$version" -o "$root/$name-$arch" "${p#* }"
  done
  lipo -create -output "$app/Contents/MacOS/$name" "$root/$name-arm64" "$root/$name-amd64"
  rm "$root/$name-arm64" "$root/$name-amd64"
done

for n in 16 32 128 256; do
  sips -z $n $n assets/seif-256.png --out "$root/seif.iconset/icon_${n}x${n}.png" >/dev/null
done
iconutil -c icns -o "$app/Contents/Resources/seif.icns" "$root/seif.iconset"
sed "s/VERSION/$version/" packaging/Info.plist > "$app/Contents/Info.plist"
plutil -lint "$app/Contents/Info.plist"
cp -R packaging/ru.lproj "$app/Contents/Resources/"
plutil -lint "$app/Contents/Resources/ru.lproj/InfoPlist.strings"
cp LICENSE "$app/Contents/Resources/LICENSE.txt"
go run ./tools/notices -os darwin -o "$app/Contents/Resources/THIRD-PARTY-NOTICES.txt"
cp -R dist/chrome/extension "$root/image/Chrome extension"
ln -s /Applications "$root/image/Applications"

# Подпись без сертификата Apple: без неё процессоры Apple программу не запустят.
codesign --force --sign - "$app/Contents/MacOS/seif"
codesign --force --sign - "$app"
codesign --verify --deep --strict "$app"
hdiutil create -quiet -volname Seif -srcfolder "$root/image" -format UDZO "$root/Seif-$version-macos.dmg"
rm -rf "$root/seif.iconset"
ls -l "$root"
