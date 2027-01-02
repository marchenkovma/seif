# Безопасность Сейфа

[English](#english)

**Независимого аудита у Сейфа не было.** Ниже — то, что проверяется автоматически и что каждый может повторить. Это снижает риск ошибок, но не заменяет проверку специалистами.

## Сообщить об уязвимости

Напишите закрыто: [Security → Report a vulnerability](https://github.com/marchenkovma/seif/security/advisories/new). Не присылайте свою базу и настоящие пароли. Исправления выходят для последней версии.

## Что проверяется

Проверки запускаются при каждом изменении кода и раз в неделю. [Результаты открыты](https://github.com/marchenkovma/seif/actions/workflows/security.yml).

| Обещание | Как проверяется |
|---|---|
| Пароли зашифрованы AES-256-GCM, ключ получен через Argon2id (256 МиБ, 3 прохода, 4 потока) | [Отдельная программа на Python](tests/security/format.py), написанная по описанию формата, расшифровывает базу Сейфа, а Сейф открывает её базу |
| Изменённый файл базы не откроется | [Фаззинг](internal/vault/fuzz_test.go): в файле меняют, обрезают и дописывают случайные байты |
| Испорченные файлы и запросы не роняют программу | Фаззинг файла базы, CSV и запросов расширения |
| Пароль получает только сайт из записи | [Поддельные адреса](internal/bridge/fuzz_test.go): похожие буквы, поддомены, `http` вместо `https`, настоящее имя внутри чужого адреса |
| Сейф не обращается к сети | [В программах нет сетевого кода](tests/security/network_test.go) для Windows, Linux и macOS. В Linux ещё [записываются системные вызовы](tests/security/network.sh) во время работы |
| Отвечает только нашему расширению | Запрос от другого расширения получает отказ |
| В Go и библиотеках нет известных уязвимостей, которые затрагивают Сейф | govulncheck |
| В коде нет типичных опасных мест | gosec и CodeQL |
| В истории кода нет ключей и паролей | Gitleaks |

**Чего эти проверки не показывают.** Окно рисует системный движок (WebView2, WebKitGTK, WebKit), и он Сейфу не подчиняется: странице сеть запрещена, но за сам движок отвечает его разработчик. Расширение работает внутри Chrome. Системные вызовы в Windows и macOS не записываются.

## От чего Сейф не защищает

- От вредоносной программы под вашей учётной записью: она может перехватить мастер-пароль или прочитать память.
- От простого мастер-пароля: украденный файл базы можно подбирать сколько угодно.
- От забытого мастер-пароля и потерянного файла: восстановить их нельзя.
- Если адрес в записи указан без `https://`, она подойдёт и для `http://` этого сайта, а без порта — для любого его порта.

Подробнее: [руководство](docs/GUIDE.md#от-чего-сейф-не-защищает).

## Проверить скачанный файл

Контрольная сумма должна совпасть со строкой в `SHA256SUMS.txt`, команды есть в [руководстве](docs/GUIDE.md#проверить-файл).

Начиная с версии 0.15.0 GitHub подтверждает, что файл собран из кода этого репозитория. Нужна программа [GitHub CLI](https://cli.github.com):

```bash
gh attestation verify файл -R marchenkovma/seif
```

В каждом выпуске с 0.15.0 есть и список библиотек с лицензиями: `seif-…-sbom.cdx.json`.

---

## English

**Seif has not been independently audited.** Below is what is checked automatically and what anyone can repeat. It lowers the risk of mistakes but does not replace a review by experts.

### Report a vulnerability

Write privately: [Security → Report a vulnerability](https://github.com/marchenkovma/seif/security/advisories/new). Do not send your vault or real passwords. Fixes are released for the latest version.

### What is checked

The checks run on every code change and once a week. [The results are public](https://github.com/marchenkovma/seif/actions/workflows/security.yml).

| Promise | How it is checked |
|---|---|
| Passwords are encrypted with AES-256-GCM, the key comes from Argon2id (256 MiB, 3 passes, 4 threads) | [A separate Python program](tests/security/format.py), written from the format description, decrypts a Seif vault, and Seif opens a vault made by that program |
| A modified vault file does not open | [Fuzzing](internal/vault/fuzz_test.go): random bytes of the file are changed, cut off and appended |
| Broken files and requests do not crash the program | Fuzzing of the vault file, CSV and extension requests |
| Only the site in the entry gets the password | [Fake addresses](internal/bridge/fuzz_test.go): look-alike letters, subdomains, `http` instead of `https`, the real name inside another address |
| Seif does not use the network | [The programs contain no network code](tests/security/network_test.go) on Windows, Linux and macOS. On Linux, [system calls are also recorded](tests/security/network.sh) while Seif runs |
| Only our extension gets an answer | A request from another extension is refused |
| No known vulnerabilities in Go and the libraries that affect Seif | govulncheck |
| No typical dangerous code | gosec and CodeQL |
| No keys or passwords in the code history | Gitleaks |

**What these checks do not show.** The window is drawn by the system engine (WebView2, WebKitGTK, WebKit), which Seif does not control: the page is forbidden any network access, but the engine itself is its developer's responsibility. The extension runs inside Chrome. System calls are not recorded on Windows and macOS.

### What Seif does not protect from

- Malware running under your account: it can capture the master password or read memory.
- A weak master password: a stolen vault file can be guessed at without limit.
- A forgotten master password or a lost file: they cannot be recovered.
- If the address in an entry has no `https://`, the entry also matches the `http://` version of that site, and without a port it matches any port.

More: [guide](docs/GUIDE.en.md#what-seif-does-not-protect-from).

### Check a downloaded file

The checksum must match the line in `SHA256SUMS.txt`; the commands are in the [guide](docs/GUIDE.en.md#check-the-file).

From version 0.15.0, GitHub confirms that a file was built from the code in this repository. You need [GitHub CLI](https://cli.github.com):

```bash
gh attestation verify file -R marchenkovma/seif
```

Each release from 0.15.0 also has a list of libraries and their licences: `seif-…-sbom.cdx.json`.
