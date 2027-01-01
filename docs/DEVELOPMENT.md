# Разработка

## Сборка

Нужен Go 1.26. Если его нет в `PATH`, скрипты ищут его в `~/.local/go`.

```bash
./build.sh               # проверки, тесты и dist/seif.exe
./build-window.sh        # окно для Windows: dist/window
./build-ext.sh           # расширения Chrome: dist/variant-a и dist/variant-b
./package.sh             # окно, расширения и файлы выпуска: dist/release
go build -o seif .       # консольная программа для своей системы
```

Версия записана в файле `VERSION`.

`WebView2Loader.dll` должен лежать рядом с `seif-window.exe`.

## Проверка

```bash
go test ./...
./build-ext.sh && PLAYWRIGHT_FROM=/путь/к/проекту tests/e2e/run.sh
```

Браузерным сценариям нужны Node 22, `xvfb-run`, `libXtst`, Chromium от Playwright и любой проект, где установлен `playwright-core`.

## Автосборка и выпуск

GitHub Actions (`.github/workflows/build.yml`) при каждой отправке кода запускает тесты в Windows, macOS и Linux, собирает установщик (`installer/seif.iss`, Inno Setup 6) и проверяет его на чистой Windows: установка, запуск окна, обновление, удаление (`installer/test.ps1`). Готовые файлы лежат в артефакте `release`, снимки экрана — в `screenshots`.

Выпуск: поменяйте `VERSION`, отправьте код, затем метку `v<версия>`. Появится черновик на странице Releases, публикуется он вручную.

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
tools/notices            лицензии библиотек для готовой сборки
installer                установщик для Windows и его проверка
```

Автономное расширение хранит базу в IndexedDB. При удалении расширения или профиля Chrome она пропадает, остаётся только сохранённая копия.

## Переводы

Все тексты лежат в `internal/i18n/locales/*.json`, по файлу на язык, русский — в `ru.json`. В коде стоят ключи: `i18n.T("list.count", n)` в Go, `t('list.count', n)` в JavaScript, `<h2>settings.title</h2>` и `placeholder="list.search"` в HTML. `{0}`, `{1}` — места для значений.

- **Исправить текст:** поменяйте его в файле своего языка, код трогать не нужно. Если изменился смысл, обновите и другие языки, а лучше заведите новый ключ: тесты изменение смысла не заметят.
- **Новый текст:** придумайте ключ и добавьте его во все файлы.
- **Новый язык:** скопируйте `en.json` или `ru.json`, переведите значения и добавьте строку в `Languages` (`internal/i18n/i18n.go`). Если в Excel на этом языке своя кодировка, добавьте её в `legacyEncoding` (`internal/importer/csv.go`).

`go test ./internal/i18n` покажет пропущенные и лишние ключи, потерянные `{0}` и тексты, написанные прямо в коде. Тексты установщика лежат отдельно, в `installer/seif.iss`.

## Чего в Сейфе нет намеренно

Автонабора, значка в трее, глобальных клавиш и опроса клавиатуры. Такое сочетание антивирусы принимают за вредоносную программу: так уже было с версией 0.2. Сейф читает ввод только своего окна и ничего не печатает в чужие.
