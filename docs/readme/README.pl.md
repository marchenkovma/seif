<div align="center">

<img src="../../assets/seif-256.png" width="112" alt="">

# Seif

Menedżer haseł bez sieci i bez chmury.<br>Wszystkie hasła są w jednym zaszyfrowanym pliku na Twoim komputerze.

[![build](https://github.com/marchenkovma/seif/actions/workflows/build.yml/badge.svg)](https://github.com/marchenkovma/seif/actions/workflows/build.yml)
[![MIT](https://img.shields.io/badge/license-MIT-1f6b52)](../../LICENSE)
![Windows, Linux, macOS](https://img.shields.io/badge/Windows%20%C2%B7%20Linux%20%C2%B7%20macOS-1f6b52)

<a href="#pobierz">Pobierz</a> · <a href="#rozszerzenie-chrome">Rozszerzenie Chrome</a> · <a href="#bezpieczeństwo">Bezpieczeństwo</a> · <a href="../guides/user/guide.en.md">Przewodnik (ang.)</a> · <a href="https://marchenkovma.github.io/seif/en/">marchenkovma.github.io/seif</a>

<sub><a href="../../README.md">Русский</a> · <a href="README.en.md">English</a> · <a href="README.uk.md">Українська</a> · <a href="README.de.md">Deutsch</a> · <a href="README.es.md">Español</a> · <a href="README.fr.md">Français</a> · <b>Polski</b> · <a href="README.pt-BR.md">Português (Brasil)</a> · <a href="README.zh-CN.md">简体中文</a> · <a href="README.ja.md">日本語</a></sub>

<img src="../../docs/images/hero-en.png" width="860" alt="Okno Seif i rozszerzenie Chrome">

<a href="https://marchenkovma.github.io/seif/en/?play#video"><img src="../../docs/images/video-play.jpg" width="860" alt="Zobacz film (1 minuta, po rosyjsku)"></a>

<a href="https://marchenkovma.github.io/seif/en/?play#video">Zobacz film (1 minuta, po rosyjsku)</a>

</div>

## Co potrafi

- **Jeden plik.** `notes.dat` można skopiować na pendrive lub do chmury: bez hasła głównego jest bezużyteczny.
- **Bez sieci.** Bez konta, bez serwera i bez statystyk.
- **Okno, konsola i Chrome.** Wszystkie trzy korzystają z tej samej bazy, nawet jednocześnie.
- **Wypełnianie formularzy.** Przyciskiem lub Ctrl+Shift+Y i tylko wtedy, gdy adres strony w całości zgadza się z adresem wpisu.
- **Silne hasła.** Seif sam je tworzy, a to, co skopiujesz, usuwa ze schowka po 20 sekundach.
- **Łatwa przeprowadzka.** Import z Google Chrome, KeePassXC i dowolnej tabeli CSV.
- **10 języków.** Seif używa języka systemu, inny można wybrać w ustawieniach.

> [!IMPORTANT]
> Seif nie był sprawdzany przez niezależnych specjalistów od bezpieczeństwa. Przechowuj kopię bazy i zdecyduj, czy nadaje się do Twoich haseł.

## Pobierz

Pierwsze wydanie jest w przygotowaniu. Pliki pojawią się na stronie [Releases](https://github.com/marchenkovma/seif/releases).

| System | Plik | Uwagi |
|---|---|---|
| **Windows 10 i 11** | `Seif-Setup-….exe` | instalator, bez uprawnień administratora |
| | `Seif-…-portable.zip` | bez instalacji, na przykład z pendrive’a |
| **Linux** | `seif-…-linux-….deb`, `.rpm`, `.tar.gz` | dla amd64 i arm64, wymaga WebKitGTK |
| **macOS** | `Seif-…-macos.dmg` | Apple Silicon i Intel |

Pliki nie są jeszcze podpisane, więc Windows i macOS ostrzegą przed nieznanym deweloperem. Co wtedy zrobić i jak sprawdzić sumę kontrolną, opisuje [przewodnik](../guides/user/guide.en.md#installation).

## Rozszerzenie Chrome

Rozszerzenie działa przez program: baza i klucz zostają w nim, a nie w przeglądarce.

1. Połącz Chrome: w Windows polem wyboru w instalatorze, na Macu w ustawieniach. W Linuksie robi to pakiet.
2. Otwórz `chrome://extensions`, włącz tryb dewelopera i załaduj rozpakowane rozszerzenie.
3. Wybierz folder `extension`. Gdzie się znajduje, podaje [przewodnik](../guides/user/guide.en.md#chrome-extension).

## Konsola

Aby wyszukać, po prostu pisz. Enter kopiuje hasło, Ctrl+B login, a F1 pokazuje wszystkie klawisze.

<img src="../../docs/images/console-en.png" width="720" alt="Konsola">

## Bezpieczeństwo

- Klucz powstaje z hasła głównego przez Argon2id: 256 MiB pamięci, 3 przebiegi, 4 wątki.
- Baza jest zaszyfrowana AES-256-GCM. Jeśli w pliku zmieni się choć jeden bajt, Seif odmówi jego otwarcia.
- Po 5 minutach bezczynności baza się blokuje.

Zapomnianego hasła głównego nie da się odzyskać. Przed czym Seif nie chroni, uczciwie wymienia [przewodnik](../guides/user/guide.en.md#what-seif-does-not-protect-from).

Znasz lukę w zabezpieczeniach? [Zgłoś ją prywatnie](https://github.com/marchenkovma/seif/security/advisories/new).

## Rozwój

Budowanie, testy i dodawanie tłumaczeń opisuje [docs/DEVELOPMENT.md](../DEVELOPMENT.md) (po rosyjsku).

## Licencja

[MIT](../../LICENSE)
