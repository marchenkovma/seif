#!/usr/bin/env bash
# Снимает картинки для README (docs/images) и магазина Chrome (docs/store): настоящие страницы окна и расширения
# и настоящий вывод консоли на выдуманных данных. Сначала нужен ./build-ext.sh.
# Требования те же, что у tests/e2e/run.sh.
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
export SEIF="$(cd "$here/../.." && pwd)"
export PLAYWRIGHT_FROM="${PLAYWRIGHT_FROM:-$HOME/projects/social-radar}"
export CHROMIUM="${CHROMIUM:-$(ls -d "$HOME"/.cache/ms-playwright/chromium-*/chrome-linux64/chrome | tail -1)}"
[ -x "$HOME/.local/go/bin/go" ] && export PATH="$HOME/.local/go/bin:$PATH"
export WORK="$(mktemp -d)"
trap 'kill $(jobs -p) 2>/dev/null || true; rm -rf "$WORK"' EXIT
cd "$SEIF"

# Шрифты Windows, если они есть (WSL): картинки выглядят как у большинства людей.
if [ -d /mnt/c/Windows/Fonts ]; then
  cat > "$WORK/fonts.conf" <<X
<?xml version="1.0"?><!DOCTYPE fontconfig SYSTEM "fonts.dtd">
<fontconfig><include>/etc/fonts/fonts.conf</include><dir>/mnt/c/Windows/Fonts</dir><cachedir>$WORK/fc</cachedir>
<match><test name="family"><string>system-ui</string></test><edit name="family" mode="assign" binding="strong"><string>Segoe UI</string></edit></match></fontconfig>
X
  export FONTCONFIG_FILE="$WORK/fonts.conf"
fi

go build -o "$WORK/seif" .
: > "$WORK/portable"
pids=()
for lang in ru en; do
  d="$WORK/$lang"; mkdir -p "$d/bin"; cp "$WORK/seif" "$d/"; : > "$d/portable"
  printf '#!/bin/sh\ncat >/dev/null\n' > "$d/bin/xclip"; chmod +x "$d/bin/xclip"
  python3 -I "$here/data.py" "$here/demo.csv.txt" "$lang" > "$d/demo.csv"
  SEIF_PAGE="$d/page.html" SEIF_PAGE_LANG=$lang go test -count=1 ./internal/window >/dev/null
  SEIF_TUI="$d" SEIF_TUI_CSV="$d/demo.csv" SEIF_TUI_LANG=$lang go test -count=1 -run TestShots ./internal/tui >/dev/null
  timeout 90 xvfb-run -a -s '-screen 0 2000x1600x24' node "$here/shots.mjs" "$lang" & pids+=($!)
done
bad=0; for p in "${pids[@]}"; do wait "$p" || bad=1; done
ls -l docs/images
exit $bad
