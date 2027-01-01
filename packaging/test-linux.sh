#!/usr/bin/env bash
# Проверяет пакет Linux на чистой машине: ставит, запускает, удаляет.
# Только для автосборки и контейнеров: установит и удалит Сейф в системе.
# Использование: packaging/test-linux.sh пакет.deb|пакет.rpm версия программа-проверки [папка снимков]
set -euo pipefail
pkg="$(realpath "$1")" version="$2" check="$(realpath "$3")" shots="${4:-shots}"
[ -n "${CI:-}" ] || { echo "Только для автосборки" >&2; exit 1; }
mkdir -p "$shots"; shots="$(realpath "$shots")"
sudo=""; [ "$(id -u)" = 0 ] || sudo=sudo
ok() { echo "ok  $*"; }

case "$pkg" in
  *.deb) $sudo apt-get update -qq; $sudo apt-get install -y -qq --no-install-recommends "$pkg" xvfb xauth openbox imagemagick >/dev/null ;;
  *.rpm) $sudo dnf install -y -q "$pkg" xorg-x11-server-Xvfb openbox ImageMagick >/dev/null ;;
esac
ok "пакет установлен"
[ "$(seif version)" = "seif $version" ]; ok "версия $version"
for dir in /etc/opt/chrome /etc/chromium; do
  grep -q '"path": "/usr/lib/seif/seif"' "$dir/native-messaging-hosts/by.seif.host.json"
done
ok "Chrome знает, где программа"

export HOME="$(mktemp -d)" LC_ALL=C.UTF-8
unset XDG_DATA_HOME XDG_CONFIG_HOME || true
python3 - <<'P'
import json, subprocess, struct
def ask(**r):
    b = json.dumps(r).encode()
    p = subprocess.run(['/usr/lib/seif/seif', 'chrome-extension://gmmcfifckelcfdcngcamkcjehdhcecof/'], input=struct.pack('<I', len(b)) + b, stdout=subprocess.PIPE, check=True)
    return json.loads(p.stdout[4:])
r = ask(id=1, op='create', password='package test pass')
assert r['unlocked'] and not r.get('error'), r
P
[ -s "$HOME/.local/share/seif/notes.dat" ]; ok "расширение создало базу"

export SHOTS="$shots" CHECK="$check"
export SEIF_SHOT='sleep 1; import -window root "$SHOTS/window-$0.png"'
Xvfb :97 -screen 0 1100x760x24 >/dev/null 2>&1 & xvfb=$!
trap 'kill $xvfb 2>/dev/null || true' EXIT
export DISPLAY=:97; sleep 1; (openbox >/dev/null 2>&1 &); sleep 1
"$CHECK"
# Сама установленная программа: открылась и закрывается по сигналу.
/usr/bin/seif-window & app=$!
sleep 6; import -window root "$shots/installed.png"
kill -0 $app; kill $app; wait $app; ok "seif-window открывается и закрывается"

case "$pkg" in
  *.deb) $sudo apt-get remove -y -qq seif >/dev/null ;;
  *.rpm) $sudo dnf remove -y -q seif >/dev/null ;;
esac
[ ! -e /usr/lib/seif ]; [ -s "$HOME/.local/share/seif/notes.dat" ]; ok "после удаления база на месте"
