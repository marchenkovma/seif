<div align="center">

<img src="../../assets/seif-256.png" width="112" alt="">

# Seif

Ein Passwortmanager ohne Netz und ohne Cloud.<br>Alle Passwörter liegen in einer verschlüsselten Datei auf Ihrem Computer.

[![build](https://github.com/marchenkovma/seif/actions/workflows/build.yml/badge.svg)](https://github.com/marchenkovma/seif/actions/workflows/build.yml)
[![MIT](https://img.shields.io/badge/license-MIT-1f6b52)](../../LICENSE)
![Windows, Linux, macOS](https://img.shields.io/badge/Windows%20%C2%B7%20Linux%20%C2%B7%20macOS-1f6b52)

<a href="#schnellstart">Schnellstart</a> · <a href="#download">Download</a> · <a href="#chrome-erweiterung">Chrome-Erweiterung</a> · <a href="#sicherheit">Sicherheit</a> · <a href="../GUIDE.en.md">Anleitung (engl.)</a> · <a href="https://marchenkovma.github.io/seif/en/">marchenkovma.github.io/seif</a>

<sub><a href="../../README.md">Русский</a> · <a href="README.en.md">English</a> · <a href="README.uk.md">Українська</a> · <b>Deutsch</b> · <a href="README.es.md">Español</a> · <a href="README.fr.md">Français</a> · <a href="README.pl.md">Polski</a> · <a href="README.pt-BR.md">Português (Brasil)</a> · <a href="README.zh-CN.md">简体中文</a> · <a href="README.ja.md">日本語</a></sub>

<img src="../../docs/images/hero-en.png" width="860" alt="Das Seif-Fenster und die Chrome-Erweiterung">

<a href="https://marchenkovma.github.io/seif/en/?play#video"><img src="../../docs/images/demo-en.webp" width="860" alt="Video ansehen (1 Minute, auf Englisch)"></a>

<a href="https://marchenkovma.github.io/seif/en/?play#video">Video ansehen (1 Minute, auf Englisch)</a>

</div>

## Schnellstart

1. **Seif installieren.** Laden Sie die Datei aus der [neuesten Version](https://github.com/marchenkovma/seif/releases/latest): `Seif-Setup-….exe` für Windows, `Seif-…-macos.dmg` für den Mac, `.deb` oder `.rpm` für Linux. Das System warnt vor einem unbekannten Entwickler: Was Sie anklicken, steht hier für [Windows](../GUIDE.en.md#windows-10-and-11) und den [Mac](../GUIDE.en.md#macos-12-and-later).
2. **Datenbank anlegen.** Öffnen Sie Seif und wählen Sie ein Master-Passwort. Merken Sie es sich: Es lässt sich nicht wiederherstellen.
3. **Erweiterung hinzufügen.** Installieren Sie sie aus dem [Chrome Web Store](https://chromewebstore.google.com/detail/gmmcfifckelcfdcngcamkcjehdhcecof). Auf dem Mac klicken Sie in Seif zusätzlich auf „Einstellungen“ → „Verbinden“ und starten Chrome neu. Unter Windows und Linux erledigt das die Installation.
4. **Auf einer Website anmelden.** Speichern Sie einen Eintrag mit der Adresse der Website, öffnen Sie sie und drücken Sie <kbd>Strg</kbd>+<kbd>Umschalt</kbd>+<kbd>Y</kbd> (auf dem Mac <kbd>Command</kbd>+<kbd>Shift</kbd>+<kbd>Y</kbd>).

## Was Seif kann

- **Eine Datei.** `notes.dat` lässt sich auf einen USB-Stick oder in die Cloud kopieren: Ohne Master-Passwort ist sie nutzlos.
- **Offline.** Kein Konto, kein Server, keine Statistik.
- **Fenster, Konsole und Chrome.** Alle drei arbeiten mit derselben Datenbank, auch gleichzeitig.
- **Formulare ausfüllen.** Per Schaltfläche oder Strg+Umschalt+Y und nur, wenn die Adresse der Website vollständig mit dem Eintrag übereinstimmt.
- **Starke Passwörter.** Seif erzeugt sie und löscht Kopiertes nach 20 Sekunden aus der Zwischenablage.
- **Einfacher Umzug.** Import aus Google Chrome, KeePassXC und jeder CSV-Tabelle.
- **10 Sprachen.** Seif übernimmt die Systemsprache; eine andere wählen Sie in den Einstellungen.

> [!IMPORTANT]
> Seif wurde nicht von unabhängigen Sicherheitsfachleuten geprüft. Bewahren Sie eine Kopie der Datenbank auf und entscheiden Sie selbst, ob Seif für Ihre Passwörter geeignet ist.

## Download

Die Dateien finden Sie in der [neuesten Version](https://github.com/marchenkovma/seif/releases/latest).

| System | Datei | Hinweis |
|---|---|---|
| **Windows 10 und 11** | `Seif-Setup-….exe` | Installationsprogramm, ohne Administratorrechte |
| | `Seif-…-portable.zip` | ohne Installation, zum Beispiel vom USB-Stick |
| **Linux** | `seif-…-linux-….deb`, `.rpm`, `.tar.gz` | für amd64 und arm64, benötigt WebKitGTK |
| **macOS** | `Seif-…-macos.dmg` | Apple Silicon und Intel |

Die Dateien sind noch nicht signiert, deshalb warnen Windows und macOS vor einem unbekannten Entwickler. Was dann zu tun ist und wie Sie die Prüfsumme vergleichen, steht in der [Anleitung](../GUIDE.en.md#installation).

## Chrome-Erweiterung

Die Erweiterung arbeitet über das Programm: Datenbank und Schlüssel bleiben dort und nicht im Browser. Ohne den Store lässt sich die Erweiterung aus einem Ordner laden: [so geht es](../GUIDE.en.md#installing-without-the-store).

## Konsole

Zum Suchen einfach tippen. Enter kopiert das Passwort, Strg+B den Benutzernamen, F1 zeigt alle Tasten.

<img src="../../docs/images/console-en.png" width="720" alt="Konsole">

## Sicherheit

- Der Schlüssel wird mit Argon2id aus dem Master-Passwort abgeleitet: 256 MiB Speicher, 3 Durchläufe, 4 Threads.
- Die Datenbank ist mit AES-256-GCM verschlüsselt. Ist auch nur ein Byte verändert, öffnet Seif die Datei nicht.
- Nach 5 Minuten ohne Aktivität wird die Datenbank gesperrt.

Ein vergessenes Master-Passwort lässt sich nicht wiederherstellen. Wovor Seif nicht schützt, steht offen in der [Anleitung](../GUIDE.en.md#what-seif-does-not-protect-from). Was automatisch geprüft wird und wie Sie die Dateien selbst prüfen: [Sicherheit](../../SECURITY.md#english).

Sicherheitslücke gefunden? [Bitte vertraulich melden](https://github.com/marchenkovma/seif/security/advisories/new).

## Entwicklung

Bauen, Testen und neue Übersetzungen sind in der [Entwickleranleitung](../DEVELOPMENT.md) beschrieben (auf Russisch).

## Lizenz

[MIT](../../LICENSE)
