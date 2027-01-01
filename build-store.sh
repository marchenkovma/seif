#!/usr/bin/env bash
# Готовит архив расширения для Chrome Web Store: dist/seif-store-<версия>.zip.
# Отличия от обычной папки: manifest.json в корне архива, свой значок 128×128
# и нет поля key — открытый ключ расширению назначает сам магазин.
# Использование: ./build-store.sh [версия]
set -euo pipefail
cd "$(dirname "$0")"
version="${1:-$(cat VERSION)}"
./build-ext.sh "$version" >/dev/null
python3 -I - "dist/seif-store-$version.zip" <<'P'
import json, pathlib, sys, zipfile
files = {p.relative_to('dist/chrome/extension').as_posix(): p.read_bytes() for p in sorted(pathlib.Path('dist/chrome/extension').rglob('*')) if p.is_file()}
manifest = json.loads(files['manifest.json'])
del manifest['key']
manifest['icons']['128'] = 'icon128.png'
files['manifest.json'] = json.dumps(manifest, ensure_ascii=False, indent=2).encode()
files['icon128.png'] = pathlib.Path('assets/seif-store.png').read_bytes()
with zipfile.ZipFile(sys.argv[1], 'w', zipfile.ZIP_DEFLATED) as z:
    for name, data in files.items():
        z.writestr(name, data)
P
ls -l "dist/seif-store-$version.zip"
