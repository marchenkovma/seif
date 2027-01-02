<div align="center">

<img src="../../assets/seif-256.png" width="112" alt="">

# Seif

Menedżer haseł bez sieci i bez chmury.<br>Wszystkie hasła są w jednym zaszyfrowanym pliku na Twoim komputerze.

[![build](https://github.com/marchenkovma/seif/actions/workflows/build.yml/badge.svg)](https://github.com/marchenkovma/seif/actions/workflows/build.yml)
[![MIT](https://img.shields.io/badge/license-MIT-1f6b52)](../../LICENSE)
![Windows, Linux, macOS](https://img.shields.io/badge/Windows%20%C2%B7%20Linux%20%C2%B7%20macOS-1f6b52)

<a href="#szybki-start">Szybki start</a> · <a href="#pobierz">Pobierz</a> · <a href="#rozszerzenie-chrome">Rozszerzenie Chrome</a> · <a href="#bezpieczeństwo">Bezpieczeństwo</a> · <a href="../GUIDE.en.md">Przewodnik (ang.)</a> · <a href="https://marchenkovma.github.io/seif/en/">marchenkovma.github.io/seif</a>

<sub><a href="../../README.md">Русский</a> · <a href="README.en.md">English</a> · <a href="README.uk.md">Українська</a> · <a href="README.de.md">Deutsch</a> · <a href="README.es.md">Español</a> · <a href="README.fr.md">Français</a> · <b>Polski</b> · <a href="README.pt-BR.md">Português (Brasil)</a> · <a href="README.zh-CN.md">简体中文</a> · <a href="README.ja.md">日本語</a></sub>

<img src="../../docs/images/hero-en.png" width="860" alt="Okno Seif i rozszerzenie Chrome">

<a href="https://marchenkovma.github.io/seif/en/?play#video"><img src="../../docs/images/demo-en.webp" width="860" alt="Zobacz film (1 minuta, po angielsku)"></a>

<a href="https://marchenkovma.github.io/seif/en/?play#video">Zobacz film (1 minuta, po angielsku)</a>

</div>

## Szybki start

1. **Zainstaluj Seif.** Pobierz plik z [najnowszego wydania](https://github.com/marchenkovma/seif/releases/latest): `Seif-Setup-….exe` dla Windows, `Seif-…-macos.dmg` dla Maca, `.deb` lub `.rpm` dla Linuksa. System ostrzeże przed nieznanym deweloperem: co kliknąć w [Windows](../GUIDE.en.md#windows-10-and-11) i na [Macu](../GUIDE.en.md#macos-12-and-later).
2. **Utwórz bazę.** Otwórz Seif i wymyśl hasło główne. Zapamiętaj je: nie da się go odzyskać.
3. **Dodaj rozszerzenie.** Zainstaluj je z [Chrome Web Store](https://chromewebstore.google.com/detail/gmmcfifckelcfdcngcamkcjehdhcecof). Na Macu kliknij jeszcze w Seif „Ustawienia” → „Połącz” i uruchom ponownie Chrome. W Windows i Linuksie robi to instalacja.
4. **Zaloguj się na stronie.** Zapisz wpis z adresem strony, otwórz ją i naciśnij <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>Y</kbd> (na Macu <kbd>Command</kbd>+<kbd>Shift</kbd>+<kbd>Y</kbd>).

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

Pliki znajdziesz w [najnowszym wydaniu](https://github.com/marchenkovma/seif/releases/latest).

| System | Plik | Uwagi |
|---|---|---|
| **Windows 10 i 11** | `Seif-Setup-….exe` | instalator, bez uprawnień administratora |
| | `Seif-…-portable.zip` | bez instalacji, na przykład z pendrive’a |
| **Linux** | `seif-…-linux-….deb`, `.rpm`, `.tar.gz` | dla amd64 i arm64, wymaga WebKitGTK |
| **macOS** | `Seif-…-macos.dmg` | Apple Silicon i Intel |

Pliki nie są jeszcze podpisane, więc Windows i macOS ostrzegą przed nieznanym deweloperem. Co wtedy zrobić i jak sprawdzić sumę kontrolną, opisuje [przewodnik](../GUIDE.en.md#installation).

## Rozszerzenie Chrome

Rozszerzenie działa przez program: baza i klucz zostają w nim, a nie w przeglądarce. Rozszerzenie można też dodać z folderu, bez sklepu: [jak to zrobić](../GUIDE.en.md#installing-without-the-store).

## Konsola

Aby wyszukać, po prostu pisz. Enter kopiuje hasło, Ctrl+B login, a F1 pokazuje wszystkie klawisze.

<img src="../../docs/images/console-en.png" width="720" alt="Konsola">

## Bezpieczeństwo

- Klucz powstaje z hasła głównego przez Argon2id: 256 MiB pamięci, 3 przebiegi, 4 wątki.
- Baza jest zaszyfrowana AES-256-GCM. Jeśli w pliku zmieni się choć jeden bajt, Seif odmówi jego otwarcia.
- Po 5 minutach bezczynności baza się blokuje.

Zapomnianego hasła głównego nie da się odzyskać. Przed czym Seif nie chroni, uczciwie wymienia [przewodnik](../GUIDE.en.md#what-seif-does-not-protect-from). Co jest sprawdzane automatycznie i jak samodzielnie sprawdzić pliki: [bezpieczeństwo](../../SECURITY.md#english).

Znasz lukę w zabezpieczeniach? [Zgłoś ją prywatnie](https://github.com/marchenkovma/seif/security/advisories/new).

## Rozwój

Budowanie, testy i dodawanie tłumaczeń opisuje [przewodnik dewelopera](../DEVELOPMENT.md) (po rosyjsku).

## Licencja

[MIT](../../LICENSE)
