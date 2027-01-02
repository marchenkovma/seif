#!/usr/bin/env bash
# Записывает системные вызовы Сейфа в Linux и проверяет, что он ни разу не
# обратился к сети: допускаются только сокеты внутри компьютера (экран, D-Bus).
# Использование: tests/security/network.sh seif программа-проверки-окна
# Нужны strace, python3, xvfb-run и WebKitGTK. Настоящую базу не трогает.
set -euo pipefail
seif="$(realpath "$1")" window="$(realpath "$2")"
work="$(mktemp -d)"; trap 'rm -rf "$work"' EXIT
export HOME="$work" LC_ALL=C.UTF-8 SEIF_SHOT=""; unset XDG_DATA_HOME XDG_CONFIG_HOME
trace() { strace -f -qq -o "$work/$1" -e trace=socket,connect,sendto,sendmsg,bind "${@:2}"; }

# Программа, которую запускает Chrome: создать базу, сохранить, найти, заполнить.
cat > "$work/ask.py" <<'P'
import json, struct, sys
def send(**r):
    b = json.dumps(r).encode(); sys.stdout.buffer.write(struct.pack('<I', len(b)) + b)
send(id=1, op='create', password='network test pass')
send(id=2, op='save', data=dict(title='Сайт', username='u', password='p', url='https://example.com'))
send(id=3, op='list', tabUrl='https://example.com/')
P
python3 "$work/ask.py" > "$work/in"
trace host "$seif" chrome-extension://gmmcfifckelcfdcngcamkcjehdhcecof/ < "$work/in" > "$work/out"
grep -aq '"title":"Сайт"' "$work/out" || { echo "НЕ ПРОШЛО: программа не ответила"; exit 1; }
trace window xvfb-run -a "$window"

for f in host window; do
  if grep -E 'AF_INET|AF_PACKET' "$work/$f"; then echo "НЕ ПРОШЛО: $f обращается к сети"; exit 1; fi
  echo "ok  $f: к сети не обращается, сокетов внутри компьютера: $(grep -c 'socket(AF_UNIX' "$work/$f" || true)"
done
# Проверка самой проверки: настоящее соединение она замечает.
trace self python3 -c 'import socket; socket.socket().connect_ex(("127.0.0.1", 9))'
grep -q AF_INET "$work/self"; echo "ok  проверка замечает сетевые вызовы"
