#!/usr/bin/env bash
# Внутри контейнера: готовит экран, демонстрационный сайт и запускает scene.py.
set -euo pipefail
lang="$1"; shift
trap "chmod -R a+rwX /out" EXIT
export HOME=/home/alex LANGUAGE="$lang" SEIF_LANG="$lang" LC_ALL=C.UTF-8 NO_AT_BRIDGE=1 GTK_THEME=Adwaita
mkdir -p "$HOME/.config/openbox" "$HOME/.local/share/fonts"
cp /fonts/* "$HOME/.local/share/fonts/" 2>/dev/null || true
cat > "$HOME/.config/openbox/rc.xml" <<'X'
<?xml version="1.0"?><openbox_config xmlns="http://openbox.org/3.4/rc"><applications><application class="*"><decor>no</decor><maximized>yes</maximized></application></applications></openbox_config>
X
python3 /src/tests/demo/data.py /src/tests/demo/demo.csv.txt "$lang" > /tmp/demo.csv
cp /src/assets/seif-256.png /tmp/
if [ "$lang" = ru ]; then name=Сейф; slogan="Менеджер паролей без сети и без облака"; else name=Seif; slogan="Offline password manager. No cloud, no account"; fi
sed "s/NAME/$name/; s/SLOGAN/$slogan/" /src/tests/demo/video/end.html > /tmp/end.html
openssl req -x509 -newkey rsa:2048 -nodes -days 2 -subj /CN=shop.example.com -addext subjectAltName=DNS:shop.example.com -keyout /tmp/k.pem -out /tmp/c.pem 2>/dev/null
cat /tmp/k.pem /tmp/c.pem > /tmp/site.pem
openssl x509 -in /tmp/c.pem -pubkey -noout | openssl pkey -pubin -outform der | openssl dgst -sha256 -binary | base64 > /tmp/spki
python3 /src/tests/demo/video/site.py "$lang" /tmp/site.pem &
Xvfb :5 -screen 0 2240x1400x24 >/dev/null 2>&1 & export DISPLAY=:5; sleep 1
openbox & sleep 1
python3 /src/tests/demo/video/scene.py "$lang" "$@"
