<div align="center">

<img src="../../assets/seif-256.png" width="112" alt="">

# Seif

Менеджер паролів без мережі та без хмари.<br>Усі паролі зберігаються в одному зашифрованому файлі на вашому комп’ютері.

[![build](https://github.com/marchenkovma/seif/actions/workflows/build.yml/badge.svg)](https://github.com/marchenkovma/seif/actions/workflows/build.yml)
[![MIT](https://img.shields.io/badge/license-MIT-1f6b52)](../../LICENSE)
![Windows, Linux, macOS](https://img.shields.io/badge/Windows%20%C2%B7%20Linux%20%C2%B7%20macOS-1f6b52)

<a href="#швидкий-старт">Швидкий старт</a> · <a href="#завантажити">Завантажити</a> · <a href="#розширення-chrome">Розширення Chrome</a> · <a href="#захист">Захист</a> · <a href="../GUIDE.en.md">Посібник (англ.)</a> · <a href="https://marchenkovma.github.io/seif/en/">marchenkovma.github.io/seif</a>

<sub><a href="../../README.md">Русский</a> · <a href="README.en.md">English</a> · <b>Українська</b> · <a href="README.de.md">Deutsch</a> · <a href="README.es.md">Español</a> · <a href="README.fr.md">Français</a> · <a href="README.pl.md">Polski</a> · <a href="README.pt-BR.md">Português (Brasil)</a> · <a href="README.zh-CN.md">简体中文</a> · <a href="README.ja.md">日本語</a></sub>

<img src="../../docs/images/hero-en.png" width="860" alt="Вікно Seif і розширення Chrome">

<a href="https://marchenkovma.github.io/seif/en/?play#video"><img src="../../docs/images/demo-en.webp" width="860" alt="Переглянути ролик (1 хвилина, англійською)"></a>

<a href="https://marchenkovma.github.io/seif/en/?play#video">Переглянути ролик (1 хвилина, англійською)</a>

</div>

## Швидкий старт

1. **Установіть Seif.** Завантажте файл зі сторінки [останнього випуску](https://github.com/marchenkovma/seif/releases/latest): для Windows `Seif-Setup-….exe`, для Mac `Seif-…-macos.dmg`, для Linux `.deb` або `.rpm`. Система попередить про невідомого розробника: що натиснути у [Windows](../GUIDE.en.md#windows-10-and-11) і на [Mac](../GUIDE.en.md#macos-12-and-later).
2. **Створіть базу.** Відкрийте Seif і придумайте майстер-пароль. Запам’ятайте його: відновити неможливо.
3. **Додайте розширення.** Установіть його з [Chrome Web Store](https://chromewebstore.google.com/detail/gmmcfifckelcfdcngcamkcjehdhcecof). На Mac ще натисніть у Seif «Налаштування» → «Підключити» і перезапустіть Chrome. У Windows і Linux це робить встановлення.
4. **Увійдіть на сайт.** Збережіть запис з адресою сайту, відкрийте його й натисніть <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>Y</kbd> (на Mac <kbd>Command</kbd>+<kbd>Shift</kbd>+<kbd>Y</kbd>).

## Що вміє

- **Один файл.** `notes.dat` можна скопіювати на флешку або в хмару: без майстер-пароля він ні до чого.
- **Без мережі.** Немає ні облікового запису, ні сервера, ні збору статистики.
- **Вікно, консоль і Chrome.** Усі три працюють з однією базою, навіть одночасно.
- **Заповнення форм.** Кнопкою або Ctrl+Shift+Y і лише якщо адреса сайту повністю збігається з адресою запису.
- **Надійні паролі.** Seif вигадує їх сам, а скопійоване стирає з буфера обміну через 20 секунд.
- **Простий переїзд.** Імпорт із Google Chrome, KeePassXC та будь-якої таблиці CSV.
- **10 мов.** Мова береться із системи, іншу можна вибрати в налаштуваннях.

> [!IMPORTANT]
> Незалежні фахівці з безпеки Seif не перевіряли. Зберігайте копію бази й вирішіть самі, чи підходить він для ваших паролів.

## Завантажити

Готові файли — на сторінці [останнього випуску](https://github.com/marchenkovma/seif/releases/latest).

| Система | Файл | Примітка |
|---|---|---|
| **Windows 10 і 11** | `Seif-Setup-….exe` | інсталятор, права адміністратора не потрібні |
| | `Seif-…-portable.zip` | без встановлення, наприклад із флешки |
| **Linux** | `seif-…-linux-….deb`, `.rpm`, `.tar.gz` | для amd64 та arm64, потрібен WebKitGTK |
| **macOS** | `Seif-…-macos.dmg` | Apple Silicon та Intel |

Файли поки не підписані, тому Windows і macOS попередять про невідомого розробника. Що з цим робити та як звірити контрольну суму, написано в [посібнику](../GUIDE.en.md#installation).

## Розширення Chrome

Розширення працює через програму: база й ключ залишаються в ній, а не в браузері. Без магазину розширення можна додати з папки: [як це зробити](../GUIDE.en.md#installing-without-the-store).

## Консоль

Для пошуку просто друкуйте. Enter копіює пароль, Ctrl+B — логін, F1 показує всі клавіші.

<img src="../../docs/images/console-en.png" width="720" alt="Консоль">

## Захист

- Ключ утворюється з майстер-пароля через Argon2id: 256 МіБ пам’яті, 3 проходи, 4 потоки.
- База зашифрована AES-256-GCM. Якщо у файлі змінено хоч один байт, Seif відмовиться його відкривати.
- Після 5 хвилин бездіяльності база закривається.

Забутий майстер-пароль відновити неможливо. Від чого Seif не захищає, чесно перелічено в [посібнику](../GUIDE.en.md#what-seif-does-not-protect-from). Що перевіряється автоматично і як перевірити файли самому: [безпека](../../SECURITY.md#english).

Знайшли вразливість? [Повідомте про неї приватно](https://github.com/marchenkovma/seif/security/advisories/new).

## Розробка

Збирання, перевірки й додавання перекладів описано в [посібнику розробника](../DEVELOPMENT.md) (російською).

## Ліцензія

[MIT](../../LICENSE)
