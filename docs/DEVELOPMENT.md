# Разработка

## Сборка

Нужен Go 1.26. Если его нет в `PATH`, скрипты ищут его в `~/.local/go`.

```bash
./build.sh               # проверки, тесты и dist/seif.exe
./build-window.sh        # окно для Windows: dist/window
./build-ext.sh           # расширение Chrome и seif.exe: dist/chrome
./package.sh             # окно, расширение и файлы выпуска: dist/release
./build-linux.sh         # пакеты .deb, .rpm и .tar.gz: dist/linux
./build-mac.sh           # Seif.app и образ диска (только в macOS): dist/mac
go build -o seif .       # консольная программа для своей системы
```

Версия записана в файле `VERSION`.

`WebView2Loader.dll` должен лежать рядом с `seif-window.exe`. Окно для Linux и macOS собирается без cgo: системные библиотеки загружаются при запуске.

## Проверка

```bash
go test ./...
./build-ext.sh && PLAYWRIGHT_FROM=/путь/к/проекту tests/e2e/run.sh
```

Окно в Linux и macOS проверяет `go run ./tests/window`: открывает настоящее окно, создаёт базу в своей временной папке, сохраняет запись, копирует пароль и меняет язык. Проверка пользуется буфером обмена.

Картинки для README снимает `tests/demo/run.sh`, исходник ролика — `tests/demo/video` (в контейнере, на выдуманных данных). Сам ролик собирает Recordly.

Браузерным сценариям нужны Node 22, `xvfb-run`, `libXtst`, Chromium от Playwright и любой проект, где установлен `playwright-core`.

## Автосборка и выпуск

GitHub Actions (`.github/workflows/build.yml`) при каждой отправке кода запускает тесты в Windows, macOS и Linux, собирает установщик, пакеты и образ диска и проверяет их на чистых системах: установка, запуск окна, удаление. Это делают `installer/test.ps1`, `packaging/test-linux.sh` и `packaging/test-mac.sh`. Запускать их на своём компьютере нельзя: они ставят и удаляют Сейф. Готовые файлы лежат в артефакте `release`, снимки экрана — в `screenshots`.

Выпуск: поменяйте `VERSION`, отправьте код, затем метку `v<версия>`. Появится черновик на странице Releases, публикуется он вручную.

## Сайт

Страница https://marchenkovma.github.io/seif/ лежит в папке `site`, картинки и ролик она берёт из `docs/images`. Посмотреть у себя: `site/build.sh && python3 -m http.server -d dist/site 8080`. После отправки в `main` её публикует `.github/workflows/pages.yml`.

## Структура

```
main.go                  консольная программа, команды import и passwd
cmd/seifwindow           окно для Windows, Linux и macOS
extension                расширение Chrome, работает через программу
internal/vault           формат файла, шифрование, поиск, место базы
internal/bridge          команды страниц и расширения, проверка адреса сайта
internal/agent           открытая база: очередь запросов, автоблокировка, буфер
internal/nativehost      связь с Chrome (Native Messaging)
internal/window          страница окна и её связь с базой
internal/webview         окно с WebKit в Linux и macOS
internal/chrome          подключение Chrome к Сейфу в Linux и macOS
internal/tui             консольный интерфейс (Bubble Tea)
internal/coninput        клавиатура своей консоли в Windows
internal/clip            буфер обмена
internal/importer        импорт CSV
internal/i18n            переводы
tools/genres             значок и сведения о файле для Windows
tools/genlocales         переводы для расширения
tools/notices            лицензии библиотек для готовой сборки
installer                установщик для Windows и его проверка
packaging                пакеты для Linux, приложение для macOS и их проверка
site                     сайт проекта
tests                    проверки в браузере и окне, картинки и ролик
```

## Переводы

Все тексты лежат в `internal/i18n/locales/*.json`, по файлу на язык, русский — в `ru.json`. В коде стоят ключи: `i18n.T("list.count", n)` в Go, `t('list.count', n)` в JavaScript, `<h2>settings.title</h2>` и `placeholder="list.search"` в HTML. `{0}`, `{1}` — места для значений.

- **Исправить текст:** поменяйте его в файле своего языка, код трогать не нужно. Если изменился смысл, обновите и другие языки, а лучше заведите новый ключ: тесты изменение смысла не заметят.
- **Новый текст:** придумайте ключ и добавьте его во все файлы.
- **Новый язык:** скопируйте `en.json` или `ru.json`, переведите значения и добавьте строку в `Languages` (`internal/i18n/i18n.go`). Если в Excel на этом языке своя кодировка, добавьте её в `legacyEncoding` (`internal/importer/csv.go`).

`go test ./internal/i18n` покажет пропущенные и лишние ключи, потерянные `{0}` и тексты, написанные прямо в коде. Тексты установщика лежат отдельно, в `installer/seif.iss`.

## Чего в Сейфе нет намеренно

Автонабора, значка в трее, глобальных клавиш и опроса клавиатуры. Такое сочетание антивирусы принимают за вредоносную программу: так уже было с версией 0.2. Сейф читает ввод только своего окна и ничего не печатает в чужие.

Публикация расширения описана в [отдельной инструкции](guides/developer/chrome-store.md).
