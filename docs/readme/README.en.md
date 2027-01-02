<div align="center">

<img src="../../assets/seif-256.png" width="112" alt="">

# Seif

A password manager with no network and no cloud.<br>All your passwords live in one encrypted file on your computer.

[![build](https://github.com/marchenkovma/seif/actions/workflows/build.yml/badge.svg)](https://github.com/marchenkovma/seif/actions/workflows/build.yml)
[![MIT](https://img.shields.io/badge/license-MIT-1f6b52)](../../LICENSE)
![Windows, Linux, macOS](https://img.shields.io/badge/Windows%20%C2%B7%20Linux%20%C2%B7%20macOS-1f6b52)

<a href="#quick-start">Quick start</a> · <a href="#download">Download</a> · <a href="#chrome-extension">Chrome extension</a> · <a href="#security">Security</a> · <a href="../GUIDE.en.md">Guide</a> · <a href="https://marchenkovma.github.io/seif/en/">marchenkovma.github.io/seif</a>

<sub><a href="../../README.md">Русский</a> · <b>English</b> · <a href="README.uk.md">Українська</a> · <a href="README.de.md">Deutsch</a> · <a href="README.es.md">Español</a> · <a href="README.fr.md">Français</a> · <a href="README.pl.md">Polski</a> · <a href="README.pt-BR.md">Português (Brasil)</a> · <a href="README.zh-CN.md">简体中文</a> · <a href="README.ja.md">日本語</a></sub>

<img src="../../docs/images/hero-en.png" width="860" alt="The Seif window and the Chrome extension">

<a href="https://marchenkovma.github.io/seif/en/?play#video"><img src="../../docs/images/demo-en.webp" width="860" alt="Watch the demo (1 minute)"></a>

<a href="https://marchenkovma.github.io/seif/en/?play#video">Watch the demo (1 minute)</a>

</div>

## Quick start

1. **Install Seif.** Download the file from the [latest release](https://github.com/marchenkovma/seif/releases/latest): `Seif-Setup-….exe` for Windows, `Seif-…-macos.dmg` for Mac, `.deb` or `.rpm` for Linux. The system will warn about an unknown developer: what to click on [Windows](../GUIDE.en.md#windows-10-and-11) and on a [Mac](../GUIDE.en.md#macos-12-and-later).
2. **Create a vault.** Open Seif and choose a master password. Remember it: it cannot be recovered.
3. **Add the extension.** Install it from the [Chrome Web Store](https://chromewebstore.google.com/detail/gmmcfifckelcfdcngcamkcjehdhcecof). On a Mac, also click Settings → Connect in Seif and restart Chrome. On Windows and Linux the installation does this.
4. **Sign in to a site.** Save an entry with the site address, open the site and press <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>Y</kbd> (<kbd>Command</kbd>+<kbd>Shift</kbd>+<kbd>Y</kbd> on a Mac).

## What it does

- **One file.** Copy `notes.dat` to a USB stick or a cloud drive: it is useless without the master password.
- **Offline.** No account, no server, no telemetry.
- **Window, console and Chrome.** All three work with the same vault, even at the same time.
- **Form filling.** By a button or Ctrl+Shift+Y, and only if the site address fully matches the entry.
- **Strong passwords.** Seif makes them up for you and clears what you copied from the clipboard after 20 seconds.
- **Easy move.** Import from Google Chrome, KeePassXC and any CSV table.
- **10 languages.** Seif follows the system language; you can pick another one in Settings.

> [!IMPORTANT]
> Seif has not been audited by independent security experts. Keep a copy of your vault and decide for yourself whether it suits your passwords.

## Download

Get the files from the [latest release](https://github.com/marchenkovma/seif/releases/latest).

| System | File | Note |
|---|---|---|
| **Windows 10 and 11** | `Seif-Setup-….exe` | installer, no administrator rights needed |
| | `Seif-…-portable.zip` | no installation, for example from a USB stick |
| **Linux** | `seif-…-linux-….deb`, `.rpm`, `.tar.gz` | for amd64 and arm64, needs WebKitGTK |
| **macOS** | `Seif-…-macos.dmg` | Apple Silicon and Intel |

The files are not signed yet, so Windows and macOS will warn about an unknown developer. The [guide](../GUIDE.en.md#installation) explains what to do and how to check the checksum.

## Chrome extension

The extension works through the program: the vault and the key stay there, not in the browser. You can also add the extension from a folder, without the store: [how to do it](../GUIDE.en.md#installing-without-the-store).

## Console

Just type to search. Enter copies the password, Ctrl+B the username, F1 shows all the keys.

<img src="../../docs/images/console-en.png" width="720" alt="Console">

## Security

- The key is derived from the master password with Argon2id: 256 MiB of memory, 3 passes, 4 threads.
- The vault is encrypted with AES-256-GCM. If a single byte of the file has changed, Seif refuses to open it.
- The vault locks after 5 minutes of inactivity.

A forgotten master password cannot be recovered. What Seif does not protect from is listed honestly in the [guide](../GUIDE.en.md#what-seif-does-not-protect-from). What is checked automatically and how to check the files yourself: [security](../../SECURITY.md#english).

Found a vulnerability? [Report it privately](https://github.com/marchenkovma/seif/security/advisories/new).

## Development

Building, testing and adding translations are described in the [developer guide](../DEVELOPMENT.md) (in Russian).

## License

[MIT](../../LICENSE)
