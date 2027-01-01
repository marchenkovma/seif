#!/usr/bin/env bash
# Собирает сайт marchenkovma.github.io/seif в dist/site. Посмотреть у себя:
# site/build.sh && python3 -m http.server -d dist/site 8080
set -euo pipefail
cd "$(dirname "$0")/.."
rm -rf dist/site && mkdir -p dist/site/images
cp -r site/{index.html,privacy.html,en,fonts,style.css,script.js} dist/site/
cp docs/images/*.{png,jpg,mp4} assets/seif-{32,256}.png dist/site/images/
