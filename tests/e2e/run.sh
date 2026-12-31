#!/usr/bin/env bash
# Проверяет расширения и страницу окна в настоящем Chromium под Linux.
# Перед запуском собрать расширения: ./build-ext.sh
# Нужны node, xvfb-run, python3 и Chromium от Playwright. Сам playwright-core
# берётся из проекта PLAYWRIGHT_FROM (там должен быть node_modules).
# seif.exe не запускается: вместо него собирается версия для Linux.
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
export SEIF="$(cd "$here/../.." && pwd)"
export PLAYWRIGHT_FROM="${PLAYWRIGHT_FROM:-$HOME/projects/social-radar}"
export CHROMIUM="${CHROMIUM:-$(ls -d "$HOME"/.cache/ms-playwright/chromium-*/chrome-linux64/chrome | tail -1)}"
[ -x "$HOME/.local/go/bin/go" ] && export PATH="$HOME/.local/go/bin:$PATH"
w="$(mktemp -d)"
[ -n "${KEEP:-}" ] && echo "$w"
trap 'kill $(jobs -p) 2>/dev/null || true; [ -n "${KEEP:-}" ] || rm -rf "$w"' EXIT
cp "$here"/*.mjs "$here/keys.py" "$w/"
for f in "$here"/*.csv.txt; do cp "$f" "$w/$(basename "$f" .txt)"; done
mkdir -p "$w"/{bin,app,app2,app3,app4,app5}
# Базы сценариев лежат рядом с программой; настоящую базу тесты не трогают.
for d in app app2 app3 app4 app5; do : > "$w/$d/portable"; done
export XDG_DATA_HOME="$w/data"
# Сценарии ищут русские надписи; другие языки проверяет lang.mjs.
export SEIF_LANG=ru LANGUAGE=ru

# Поддельный xclip: буфер обмена в файле, у каждого сценария свой.
cat > "$w/bin/xclip" <<'X'
#!/bin/sh
case "$*" in *-o*) cat "$FAKECLIP" 2>/dev/null;; *) cat > "$FAKECLIP";; esac
X
chmod +x "$w/bin/xclip"

cd "$SEIF"
go build -o "$w/app/seif" .
for d in app2 app3 app4 app5; do cp "$w/app/seif" "$w/$d/"; done
SEIF_PAGE="$w/page.html" go test -count=1 ./internal/window
for l in en de pt-BR ja; do SEIF_PAGE="$w/page-$l.html" SEIF_PAGE_LANG=$l go test -count=1 ./internal/window; done

# Тестовая база с боевыми параметрами Argon2id; пароль — test master pass.
python3 -I - "$w" <<'P'
import os, pty, sys, time
w = sys.argv[1]
pid, fd = pty.fork()
if pid == 0:
    os.execv(w + '/app/seif', ['seif', 'import', w + '/t.csv'])
buf = b''
for want in ('Новый мастер-пароль: ', 'Ещё раз: '):
    while want.encode() not in buf:
        buf += os.read(fd, 4096)
    buf = b''
    time.sleep(.2)
    os.write(fd, b'test master pass\n')
try:
    while os.read(fd, 4096):
        pass
except OSError:
    pass
sys.exit(os.waitstatus_to_exitcode(os.waitpid(pid, 0)[1]))
P
cp "$w/app/notes.dat" "$w/real.dat"

cd "$w"
node server.mjs &
sleep .5
pids=()
for run in "fill a" "fill b" "variant-a c" "variant-b d" "window w" "lang l" "auth h"; do
  set -- $run
  timeout 90 xvfb-run -a node "$1.mjs" "$2" > "$2.log" 2>&1 & pids+=($!)
done
bad=0
for p in "${pids[@]}"; do wait "$p" || bad=1; done
grep -h -v ' ok ' ./*.log || true
echo "проверок пройдено: $(cat ./*.log | grep -c ' ok ')"
[ "$bad" = 0 ] || { echo "ЕСТЬ ОШИБКИ" >&2; exit 1; }
