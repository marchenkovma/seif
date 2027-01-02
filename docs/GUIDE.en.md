# Seif guide

[About Seif](readme/README.en.md) · [Русский](GUIDE.md)

## Installation

Get the files from the [latest release](https://github.com/marchenkovma/seif/releases/latest). They are built by [GitHub Actions](https://github.com/marchenkovma/seif/actions) from the code in this repository.

### Windows 10 and 11

- **`Seif-Setup-….exe`**: the installer. It installs Seif for the current user and does not ask for administrator rights. Uninstalling Seif does not delete your passwords.
- **`Seif-…-portable.zip`**: a folder that works without installation, for example from a USB stick. The vault is kept in the same folder.
- **`seif-extension-….zip`**: the Chrome extension for installing without the store. Both files above already contain it.

The window requires Microsoft Edge WebView2 Runtime, which Windows 11 usually already has. The files are not signed yet, so you may see a blue window saying “Windows protected your PC”: click “More info”, then “Run anyway”.

### Linux

```bash
sudo apt install ./seif-…-linux-amd64.deb    # Debian, Ubuntu
sudo dnf install ./seif-…-linux-amd64.rpm    # Fedora
```

The package installs the window (`seif-window`), the console program (`seif`) and the extension, and tells Chrome and Chromium where to find Seif. On ARM, take the file with `arm64`. On other systems unpack the `….tar.gz`: the window needs WebKitGTK 4.1 or 4.0, and the console needs `wl-copy`, `xclip` or `xsel` for the clipboard.

### macOS 12 and later

The app runs on Apple Silicon and Intel. Open `Seif-…-macos.dmg` and drag Seif to Applications.

<img src="images/mac-install.png" width="560" alt="Dragging the Seif icon to the Applications folder">

Seif is not signed with an Apple certificate, so macOS blocks the first launch. You need to allow it once:

1. Open Seif from Applications. In the warning, click **Done**, not “Move to Trash”.
2. Open the Apple menu in the top left corner of the screen → **System Settings**.
3. Choose **Privacy & Security** in the sidebar. Scroll the sidebar down if you do not see it.
4. Scroll the right side down to **Security**. It says that Seif was blocked. Click **Open Anyway** next to it.
5. Confirm once more and enter your Mac password. From then on Seif opens as usual.

<img src="images/mac-allow.png" width="720" alt="System Settings: 1 is Privacy &amp; Security in the sidebar, 2 is the Open Anyway button">

The screenshot is from a Mac in Russian: 1 is Privacy & Security, 2 is Open Anyway.

**No Open Anyway button?** It is shown for about an hour after you try to open the app. Open Seif again and return to the settings.

**On macOS 12** this section is called Security & Privacy, and the button is on the General tab.

Button names differ slightly between macOS versions. Apple's instructions: [open an app from an unknown developer](https://support.apple.com/guide/mac-help/mh40616/mac).

### Check the file

The checksum must match the line in `SHA256SUMS.txt`.

| System | Command |
|---|---|
| Windows (PowerShell) | `Get-FileHash file` |
| Linux | `sha256sum file` |
| macOS | `shasum -a 256 file` |

## Chrome extension

The extension needs the Seif program on the same computer: the vault and the key stay in the program, not in the browser.

1. Connect Chrome to Seif:
   - **Windows:** leave “Connect to Google Chrome” ticked in the installer, or run `install.cmd` in the portable version. One registry value is added for the current user.
   - **Linux:** the package has already done it. If you unpacked the archive, open Settings → Google Chrome in Seif and click Connect.
   - **macOS:** Settings → Google Chrome → Connect. Move Seif to Applications first.
2. Install the extension from the [Chrome Web Store](https://chromewebstore.google.com/detail/gmmcfifckelcfdcngcamkcjehdhcecof). Chrome will keep it up to date.

If you added the extension from a folder before, remove it at `chrome://extensions` first. Your passwords will stay: they are kept in the program. Automatic sign-in will have to be turned on again for your sites.

### Installing without the store

Connect Chrome as described above, but take the extension from a folder instead of the store:

1. Open `chrome://extensions`, turn on developer mode, click “Load unpacked” and select the folder:
   - **Windows:** `%LOCALAPPDATA%\Programs\Seif\extension` (paste this path into the folder window); in the portable version, `extension` next to the program;
   - **Linux:** `/usr/share/seif/extension`;
   - **macOS:** the `Chrome extension` folder from the disk image. Copy it to your Mac first, for example to Documents: Chrome reads it at every start.
2. After updating Seif, click the reload button on the extension's card.

### Filling in and signing in

**Shortcut.** Ctrl+Shift+Y (Command+Shift+Y on a Mac) fills in the form on the open page. If the vault is locked or several entries match, the Seif window opens instead. You can change the shortcut at `chrome://extensions/shortcuts`.

**Sign-in window of the browser itself** (HTTP Basic, for example from `.htaccess`). When it appears, press the shortcut or click the Seif icon and choose “Sign in automatically”. Chrome will ask for access to this one site, and from then on Seif answers instead of you: with the vault locked it asks for the master password, with several entries it asks which one to use. A wrong password is sent only once, then the usual Chrome window appears. The list of sites is in the Settings of the extension, where access can be turned off. Chrome itself remembers such a sign-in until the browser is closed, even if the vault is locked. Chrome also lists `seif.invalid` in the extension details: this site does not exist, it is there so that Chrome lets the extension listen for sign-in prompts.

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

Just type to search. Enter copies the password, Ctrl+B the username; F1 shows all the keys.

## Import

- **Chrome:** `chrome://password-manager/settings` → “Export passwords”.
- **KeePassXC:** “Database” → “Export” → “CSV File”. One-time codes (TOTP) are not imported.
- **Your own table:** CSV with the header `title;username;password;url;folder;notes`.

Delete the CSV afterwards: the passwords in it are not encrypted.

## How it is protected

- The key is derived from the master password with Argon2id: 256 MiB of memory, 3 passes, 4 threads.
- The file is encrypted with AES-256-GCM. If even one byte is changed, Seif refuses to open it. The format is described in [`internal/vault/vault.go`](../internal/vault/vault.go).
- Every save replaces the file atomically and keeps the previous version in `notes.dat.bak`.
- The vault locks after 5 minutes of inactivity. A copied password is cleared from the clipboard after 20 seconds and, on Windows, is kept out of the Win+V history.

## What Seif does not protect from

- Malware already running under your account can record the master password or read the memory. No password manager protects from that.
- Go cannot guarantee that every copy of a string is erased from memory. The key is wiped on a best-effort basis.
- The window is drawn by the system engine (Edge WebView2 on Windows, WebKitGTK on Linux, WebKit on macOS), so an open entry gets into its memory too. The page itself is forbidden any network access.
- On Linux and macOS, a clipboard history program may keep a copied password. Turn its history off, or fill passwords in with the extension instead of copying them.
- After the master password is changed, `notes.dat.bak` still opens with the old one.

Found a vulnerability? Please report it privately: [Security → Report a vulnerability](https://github.com/marchenkovma/seif/security/advisories/new).
