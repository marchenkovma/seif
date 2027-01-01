<div align="center">

<img src="../../assets/seif-256.png" width="112" alt="">

# Seif

Менеджер паролів без мережі та без хмари.<br>Усі паролі зберігаються в одному зашифрованому файлі на вашому комп’ютері.

[![build](https://github.com/marchenkovma/seif/actions/workflows/build.yml/badge.svg)](https://github.com/marchenkovma/seif/actions/workflows/build.yml)
[![MIT](https://img.shields.io/badge/license-MIT-1f6b52)](../../LICENSE)
![Windows, Linux, macOS](https://img.shields.io/badge/Windows%20%C2%B7%20Linux%20%C2%B7%20macOS-1f6b52)

<a href="#завантажити">Завантажити</a> · <a href="#розширення-chrome">Розширення Chrome</a> · <a href="#захист">Захист</a> · <a href="../guides/user/guide.en.md">Посібник (англ.)</a> · <a href="https://marchenkovma.github.io/seif/en/">marchenkovma.github.io/seif</a>

<sub><a href="../../README.md">Русский</a> · <a href="README.en.md">English</a> · <b>Українська</b> · <a href="README.de.md">Deutsch</a> · <a href="README.es.md">Español</a> · <a href="README.fr.md">Français</a> · <a href="README.pl.md">Polski</a> · <a href="README.pt-BR.md">Português (Brasil)</a> · <a href="README.zh-CN.md">简体中文</a> · <a href="README.ja.md">日本語</a></sub>

<img src="../../docs/images/hero-en.png" width="860" alt="Вікно Seif і розширення Chrome">

<a href="https://marchenkovma.github.io/seif/en/?play#video"><img src="../../docs/images/video-play.jpg" width="860" alt="Переглянути ролик (1 хвилина, російською)"></a>

<a href="https://marchenkovma.github.io/seif/en/?play#video">Переглянути ролик (1 хвилина, російською)</a>

</div>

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

Перший випуск готується. Файли з’являться на сторінці [Releases](https://github.com/marchenkovma/seif/releases).

| Система | Файл | Примітка |
|---|---|---|
| **Windows 10 і 11** | `Seif-Setup-….exe` | інсталятор, права адміністратора не потрібні |
| | `Seif-…-portable.zip` | без встановлення, наприклад із флешки |
| **Linux** | `seif-…-linux-….deb`, `.rpm`, `.tar.gz` | для amd64 та arm64, потрібен WebKitGTK |
| **macOS** | `Seif-…-macos.dmg` | Apple Silicon та Intel |

Файли поки не підписані, тому Windows і macOS попередять про невідомого розробника. Що з цим робити та як звірити контрольну суму, написано в [посібнику](../guides/user/guide.en.md#installation).

## Розширення Chrome

Розширення працює через програму: база й ключ залишаються в ній, а не в браузері.

1. Підключіть Chrome: у Windows прапорцем в інсталяторі, на Mac кнопкою підключення в налаштуваннях. У Linux це робить пакет.
2. Відкрийте `chrome://extensions`, увімкніть режим розробника й завантажте розпаковане розширення.
3. Виберіть папку `extension`. Де вона лежить, написано в [посібнику](../guides/user/guide.en.md#chrome-extension).

## Консоль

Для пошуку просто друкуйте. Enter копіює пароль, Ctrl+B — логін, F1 показує всі клавіші.

<img src="../../docs/images/console-en.png" width="720" alt="Консоль">

## Захист

- Ключ утворюється з майстер-пароля через Argon2id: 256 МіБ пам’яті, 3 проходи, 4 потоки.
- База зашифрована AES-256-GCM. Якщо у файлі змінено хоч один байт, Seif відмовиться його відкривати.
- Після 5 хвилин бездіяльності база закривається.

Забутий майстер-пароль відновити неможливо. Від чого Seif не захищає, чесно перелічено в [посібнику](../guides/user/guide.en.md#what-seif-does-not-protect-from).

Знайшли вразливість? [Повідомте про неї приватно](https://github.com/marchenkovma/seif/security/advisories/new).

## Розробка

Збирання, перевірки й додавання перекладів описано в [docs/DEVELOPMENT.md](../DEVELOPMENT.md) (російською).

## Ліцензія

[MIT](../../LICENSE)
