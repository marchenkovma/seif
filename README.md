<div align="center">

<img src="assets/seif-256.png" width="112" alt="">

# Сейф

Менеджер паролей без сети и без облака.<br>Все пароли лежат в одном зашифрованном файле на вашем компьютере.

[![build](https://github.com/marchenkovma/seif/actions/workflows/build.yml/badge.svg)](https://github.com/marchenkovma/seif/actions/workflows/build.yml)
[![MIT](https://img.shields.io/badge/license-MIT-1f6b52)](LICENSE)
![Windows, Linux, macOS](https://img.shields.io/badge/Windows%20%C2%B7%20Linux%20%C2%B7%20macOS-1f6b52)

<a href="#быстрый-старт">Быстрый старт</a> · <a href="#скачать">Скачать</a> · <a href="#расширение-chrome">Расширение Chrome</a> · <a href="#защита">Защита</a> · <a href="docs/GUIDE.md">Руководство</a> · <a href="https://marchenkovma.github.io/seif/">marchenkovma.github.io/seif</a>

<sub><b>Русский</b> · <a href="docs/readme/README.en.md">English</a> · <a href="docs/readme/README.uk.md">Українська</a> · <a href="docs/readme/README.de.md">Deutsch</a> · <a href="docs/readme/README.es.md">Español</a> · <a href="docs/readme/README.fr.md">Français</a> · <a href="docs/readme/README.pl.md">Polski</a> · <a href="docs/readme/README.pt-BR.md">Português (Brasil)</a> · <a href="docs/readme/README.zh-CN.md">简体中文</a> · <a href="docs/readme/README.ja.md">日本語</a></sub>

<img src="docs/images/hero-ru.png" width="860" alt="Окно Сейфа и расширение Chrome">

<a href="https://marchenkovma.github.io/seif/?play#video"><img src="docs/images/demo.webp" width="860" alt="Посмотреть ролик (1 минута)"></a>

<a href="https://marchenkovma.github.io/seif/?play#video">Посмотреть ролик (1 минута)</a>

</div>

## Быстрый старт

1. **Установите Сейф.** Скачайте файл со страницы [последнего выпуска](https://github.com/marchenkovma/seif/releases/latest): для Windows `Seif-Setup-….exe`, для Mac `Seif-…-macos.dmg`, для Linux `.deb` или `.rpm`. Система предупредит о неизвестном разработчике: что нажать в [Windows](docs/GUIDE.md#windows-10-и-11) и на [Mac](docs/GUIDE.md#macos-12-и-новее).
2. **Создайте базу.** Откройте Сейф и придумайте мастер-пароль. Запомните его: восстановить нельзя.
3. **Добавьте расширение.** Установите его из [Chrome Web Store](https://chromewebstore.google.com/detail/gmmcfifckelcfdcngcamkcjehdhcecof). На Mac ещё нажмите в Сейфе «Настройки» → «Подключить» и перезапустите Chrome. В Windows и Linux это делает установка.
4. **Войдите на сайт.** Сохраните запись с адресом сайта, откройте его и нажмите <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>Y</kbd> (на Mac <kbd>Command</kbd>+<kbd>Shift</kbd>+<kbd>Y</kbd>).

## Что умеет

- **Один файл.** `notes.dat` можно скопировать на флешку или в облако: без мастер-пароля он бесполезен.
- **Без сети.** Нет ни учётной записи, ни сервера, ни сбора статистики.
- **Окно, консоль и Chrome.** Все три работают с одной базой, даже одновременно.
- **Заполнение форм.** По кнопке или Ctrl+Shift+Y и только если адрес сайта целиком совпал с адресом записи.
- **Надёжные пароли.** Сейф придумывает их сам, а скопированное стирает из буфера обмена через 20 секунд.
- **Простой переезд.** Импорт из Google Chrome, KeePassXC и любой таблицы CSV.
- **10 языков.** Язык берётся из системы, другой можно выбрать в «Настройках».

> [!IMPORTANT]
> Независимые специалисты по безопасности Сейф не проверяли. Храните копию базы и решите сами, подходит ли он для ваших паролей.

## Скачать

Готовые файлы лежат на странице [последнего выпуска](https://github.com/marchenkovma/seif/releases/latest).

| Система | Файл | Примечание |
|---|---|---|
| **Windows 10 и 11** | `Seif-Setup-….exe` | установщик, права администратора не нужны |
| | `Seif-…-portable.zip` | без установки, например с флешки |
| **Linux** | `seif-…-linux-….deb`, `.rpm`, `.tar.gz` | для amd64 и arm64, нужен WebKitGTK |
| **macOS** | `Seif-…-macos.dmg` | Apple Silicon и Intel |

Файлы пока не подписаны, поэтому Windows и macOS предупредят о неизвестном разработчике. Что с этим делать и как сверить контрольную сумму, написано в [руководстве](docs/GUIDE.md#установка).

## Расширение Chrome

Расширение работает через программу: база и ключ остаются в ней, а не в браузере. Без магазина расширение можно добавить из папки: [как это сделать](docs/GUIDE.md#установка-без-магазина).

## Консоль

Для поиска просто печатайте. Enter копирует пароль, Ctrl+B — логин, F1 показывает все клавиши.

<img src="docs/images/console-ru.png" width="720" alt="Консоль">

## Защита

- Ключ получается из мастер-пароля через Argon2id: 256 МиБ памяти, 3 прохода, 4 потока.
- База зашифрована AES-256-GCM. Если в файле изменён хоть один байт, Сейф откажется его открывать.
- После 5 минут бездействия база закрывается.

Забытый мастер-пароль восстановить нельзя. От чего Сейф не защищает, честно перечислено в [руководстве](docs/GUIDE.md#от-чего-сейф-не-защищает). Что проверяется автоматически и как проверить файлы самому: [безопасность](SECURITY.md).

Нашли уязвимость? [Сообщите о ней закрыто](https://github.com/marchenkovma/seif/security/advisories/new).

## Разработка

Сборка, проверки и добавление переводов описаны в [руководстве разработчика](docs/DEVELOPMENT.md).

## Лицензия

[MIT](LICENSE)
