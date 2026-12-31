# Разработка

## Сборка

Нужен Go 1.26. Если его нет в `PATH`, скрипты ищут его в `~/.local/go`.

```bash
./build.sh 1.0.0         # проверки, тесты и dist/seif.exe
./build-window.sh 1.0.0  # окно для Windows: dist/window
./build-ext.sh 1.0.0     # расширения Chrome: dist/variant-a и dist/variant-b
go build -o seif .       # консольная программа для своей системы
```

`WebView2Loader.dll` должен лежать рядом с `seif-window.exe`.

## Проверка

```bash
go test ./...
./build-ext.sh && PLAYWRIGHT_FROM=/путь/к/проекту tests/e2e/run.sh
```

Браузерным сценариям нужны Node, `xvfb-run`, Chromium от Playwright и любой проект, где установлен `playwright-core`.

## Структура

```
main.go                  консольная программа, команды import и passwd
cmd/seifwindow           окно на WebView2 (Windows)
cmd/seifwasm             ядро автономного расширения
extension/native         расширение, которое работает через программу
extension/standalone     автономное расширение: база внутри Chrome
extension/common         общие страницы обоих расширений
internal/vault           формат файла, шифрование, поиск, место базы
internal/bridge          команды страниц и расширений, проверка адреса сайта
internal/agent           открытая база: очередь запросов, автоблокировка, буфер
internal/nativehost      связь с Chrome (Native Messaging)
internal/window          страница окна
internal/tui             консольный интерфейс (Bubble Tea)
internal/coninput        клавиатура своей консоли в Windows
internal/clip            буфер обмена
internal/importer        импорт CSV
internal/i18n            переводы
tools/genres             значок и сведения о файле для Windows
tools/genlocales         переводы для расширений
```

Автономное расширение хранит базу в IndexedDB. При удалении расширения или профиля Chrome она пропадает, остаётся только сохранённая копия.

## Переводы

Ключ перевода — русская строка: `i18n.T("Записей: {0}", n)` в Go, `t('Записей: {0}', n)` в JavaScript. Тексты в HTML переводятся сами. Переводы лежат в `internal/i18n/locales/*.json`; `go test ./internal/i18n` покажет забытые, лишние и ошибочные.

Новый язык: файл в `locales` и строка в `Languages` (`internal/i18n/i18n.go`). Если в Excel на этом языке своя кодировка, добавьте её в `legacyEncoding` (`internal/importer/csv.go`).

## Чего в Сейфе нет намеренно

Автонабора, значка в трее, глобальных клавиш и опроса клавиатуры. Такое сочетание антивирусы принимают за вредоносную программу: так уже было с версией 0.2. Сейф читает ввод только своего окна и ничего не печатает в чужие.
