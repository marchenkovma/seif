# Seif

[Русская версия](README.ru.md)

A small offline password manager. All passwords are kept in one encrypted file, `notes.dat`. Seif never connects to the network: there is no account, no cloud and no telemetry.

- **Window** for Windows, **console program** for Windows, Linux and macOS, and a **Chrome extension** that fills in sign-in forms. All of them work with the same file at the same time.
- Import from Google Chrome, KeePassXC and any CSV table.
- Interface in English, Русский, Українська, Deutsch, Español, Français, Polski, Português, 简体中文 and 日本語. The language follows the system. You can choose another one in the window, on the unlock screen or in Settings. The console program uses the same choice, `-lang de` overrides it for one run. The extension follows the language of Chrome.

> Seif has not been audited by independent security experts. Keep a copy of your vault, and decide for yourself whether that is acceptable for your passwords.

## Installation

Windows 10 and 11, 64-bit. The first release is being prepared; its files will be on the [Releases](https://github.com/marchenkovma/seif/releases) page:

- **`Seif-Setup-….exe`**: the installer. It installs Seif for the current user and does not ask for administrator rights. Uninstalling Seif does not delete your passwords.
- **`Seif-…-portable.zip`**: a folder that works without installation, for example from a USB stick. The vault is kept in the same folder.
- **`seif-extension-….zip`**: the Chrome extension on its own. Both files above already contain it.

The files are not signed yet, so Windows SmartScreen may warn about an unknown publisher. They are built by [GitHub Actions](https://github.com/marchenkovma/seif/actions) from the code in this repository; compare the checksum of your file with `SHA256SUMS.txt`: `Get-FileHash file.exe` in PowerShell.

On Linux and macOS there is only the console program for now, and it has to be built from source: see [docs/DEVELOPMENT.md](docs/DEVELOPMENT.md) (in Russian).

The Windows window requires Microsoft Edge WebView2 Runtime, which Windows 11 usually already has. On Linux the console program needs `wl-copy`, `xclip` or `xsel` for the clipboard.

### Chrome extension

The extension needs the Seif program on the same computer: the vault and the key stay in the program, not in the browser.

1. Leave “Connect to Google Chrome” ticked in the installer. In the portable version, run `install.cmd` instead. Either way, one registry value is added for the current user, so that Chrome can find Seif.
2. Open `chrome://extensions`, turn on developer mode, click “Load unpacked” and select the `extension` folder. After installation it is `%LOCALAPPDATA%\Programs\Seif\extension`: paste this path into the folder window.
3. After updating Seif, click the reload button on the extension's card.

**Shortcut.** Ctrl+Shift+Y (Command+Shift+Y on a Mac) fills in the form on the open page. If the vault is locked or several entries match, the Seif window opens instead. You can change the shortcut at `chrome://extensions/shortcuts`.

**Sign-in window of the browser itself** (HTTP Basic, for example from `.htaccess`). When it appears, press the shortcut or click the Seif icon and choose “Sign in automatically”. Chrome will ask for access to this one site, and from then on Seif answers instead of you: with the vault locked it asks for the master password, with several entries it asks which one to use. A wrong password is sent only once, then the usual Chrome window appears. The list of sites is on the Seif setup page (“About Seif”), where access can be turned off. Chrome itself remembers such a sign-in until the browser is closed, even if the vault is locked. Chrome also lists `seif.invalid` in the extension details: this site does not exist, it is there so that Chrome lets the extension listen for sign-in prompts.

A password is filled into a page only when you click the button or press the shortcut, and only if the website address fully matches the address of the entry. Subdomains do not match, an `https://` entry is not filled in on `http://`, and embedded frames never receive a password.

## Where the vault is

| System | Folder |
|---|---|
| Windows | `%APPDATA%\Seif` |
| Linux | `$XDG_DATA_HOME/seif`, usually `~/.local/share/seif` |
| macOS | `~/Library/Application Support/Seif` |

If `notes.dat` or an empty file named `portable` is next to the program, Seif keeps the vault there instead. That way it can live on a USB stick. `-f path` opens any other file.

To move from the portable version to the installed one, close Seif and Chrome and copy `notes.dat` to `%APPDATA%\Seif`. If Chrome was connected to the portable version, tick “Connect Chrome to this copy” in the installer.

**A forgotten master password cannot be recovered, and a lost file cannot either.** Copy `notes.dat` to another disk or to the cloud: without the master password it is useless to others.

## Console

```
seif                       open the vault, or create it
seif import passwords.csv  import passwords from CSV
seif passwd                change the master password
seif -lock 10m -clip 30s   lock after 10 minutes, clear the clipboard after 30 seconds
```

Just type to search. Enter copies the password, Ctrl+B the username; the other keys are shown at the bottom of the screen.

## Import

- **Chrome:** `chrome://password-manager/settings` → “Export passwords”.
- **KeePassXC:** “Database” → “Export” → “CSV File”. One-time codes (TOTP) are not imported.
- **Your own table:** CSV with the header `title;username;password;url;folder;notes`.

Delete the CSV afterwards: the passwords in it are not encrypted.

## How it is protected

- The key is derived from the master password with Argon2id: 256 MiB of memory, 3 passes, 4 threads.
- The file is encrypted with AES-256-GCM. If even one byte is changed, Seif refuses to open it. The format is described in [`internal/vault/vault.go`](internal/vault/vault.go).
- Every save replaces the file atomically and keeps the previous version in `notes.dat.bak`.
- The vault locks after 5 minutes of inactivity. A copied password is cleared from the clipboard after 20 seconds and, on Windows, is kept out of the Win+V history.

What Seif does **not** protect from:

- Malware already running under your account can record the master password or read the memory. No password manager protects from that.
- Go cannot guarantee that every copy of a string is erased from memory. The key is wiped on a best-effort basis.
- The window is drawn by Microsoft Edge WebView2, so an open entry gets into the memory of Edge processes. The page itself is forbidden any network access.
- After the master password is changed, `notes.dat.bak` still opens with the old one.

Found a vulnerability? Please report it privately: [Security → Report a vulnerability](https://github.com/marchenkovma/seif/security/advisories/new).

## License

[MIT](LICENSE)
