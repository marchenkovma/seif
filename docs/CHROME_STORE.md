# Как опубликовать расширение в Chrome Web Store

Проверено по официальным страницам Google 1 января 2027 года. Ссылки стоят рядом с каждым правилом.

## Коротко

- **За что платим.** За регистрацию разработчика, [один раз](https://developer.chrome.com/docs/webstore/register). Сумму покажет страница оплаты. На сайте Google она не названа, разработчики пишут о 5 долларах.
- **Другие расширения потом можно публиковать** с того же аккаунта, второй раз платить не нужно. По умолчанию есть [два места](https://developer.chrome.com/blog/cws-review-updates-2026) для расширений, больше можно запросить в панели разработчика.
- **Если хочется брать деньги с пользователей,** приём платежей и проверку покупки придётся сделать самим: [раздел ниже](#если-расширение-будет-платным).

## Что решить заранее

1. **Какой аккаунт Google использовать.** Почту аккаунта разработчика потом [нельзя сменить](https://developer.chrome.com/docs/webstore/register). Лучше завести отдельный аккаунт и включить в нём двухэтапную аутентификацию: кто получит к нему доступ, сможет разослать обновление всем пользователям Сейфа.
2. **Торговец вы или нет.** Для пользователей из ЕС Google [просит указать это](https://developer.chrome.com/docs/webstore/program-policies/trader-verification-faq). Статус вы определяете сами. У торговца имя, адрес и телефон видны всем на странице расширения. Если вы собираетесь продавать, уточните статус у юриста.
3. **Что выпустить раньше.** Расширение без программы не работает, поэтому сначала нужен публичный выпуск Сейфа.

## Что подготовить в проекте

- [x] **Политика конфиденциальности:** `https://marchenkovma.github.io/seif/en/privacy.html`, исходник в `site/`. Меняете, какие данные обрабатывает Сейф, — исправьте и её.
- [x] **Картинки** ([требования](https://developer.chrome.com/docs/webstore/images)) лежат в `docs/store`, их снимает `tests/demo/run.sh`. Значок магазина — `assets/seif-store.png`.
- [x] **Описание** на английском и русском: [ниже](#готовые-тексты-для-вкладки-store-listing).
- [x] **Архив** готовит `./build-store.sh`: `dist/seif-store-<версия>.zip`. Папка из `dist/release` для магазина не подходит: там `manifest.json` лежит не в корне и есть поле `key`.

## Публикация по шагам

1. Откройте [панель разработчика](https://chrome.google.com/webstore/devconsole), примите условия и оплатите регистрацию.
2. Укажите имя издателя и контактную почту и [подтвердите её](https://developer.chrome.com/docs/webstore/set-up-account).
3. Нажмите **Add new item** и загрузите архив. **Пока не отправляйте его на проверку.**
4. Магазин назначит расширению новый идентификатор вместо нашего `baogiofdhfdpegpjfaoehlgcpcijlnbj`. Сделайте шаги из [следующего раздела](#если-магазин-дал-другой-идентификатор).
5. Заполните вкладки:
   - **Store Listing:** описание, категория, языки, картинки;
   - **Privacy:** [назначение, объяснение каждого разрешения, данные](https://developer.chrome.com/docs/webstore/cws-dashboard-privacy) и ссылка на политику. Готовые тексты ниже;
   - **Distribution:** страны и видимость. Для первой пробы подойдёт [Unlisted](https://developer.chrome.com/docs/webstore/cws-dashboard-distribution): установить расширение сможет любой, у кого есть ссылка, но в поиске его не будет;
   - **Test instructions:** где скачать Сейф, как создать базу и на какой странице проверить заполнение.
6. Нажмите **Submit for Review**. Можно выбрать отложенную публикацию: после проверки есть [30 дней](https://developer.chrome.com/docs/webstore/publish/), чтобы опубликовать расширение вручную.

Для обновления увеличьте `VERSION`, загрузите новый архив на вкладке **Package** и снова отправьте на проверку.

### Готовые тексты для вкладки Store Listing

Категория — «Конфиденциальность и безопасность». Сайт — `https://marchenkovma.github.io/seif/`, поддержка — `https://github.com/marchenkovma/seif/issues`. Название и краткое описание магазин берёт из архива.

**English**

```text
Seif is an offline password manager. Your passwords are kept in one encrypted file on your own computer, and this extension fills them in on websites.

IMPORTANT: the extension works only together with the free Seif app for Windows, Linux or macOS. Install it first: https://github.com/marchenkovma/seif

WHAT IT DOES
• Fills in the username and password when you click a button or press Ctrl+Shift+Y (Command+Shift+Y on Mac)
• Offers an entry only when the site address matches exactly, which helps against look-alike sites
• Makes up strong passwords and saves new entries
• Finds entries by title, username, address or folder
• Copies a username or password and clears the clipboard after 20 seconds
• Can answer the browser's own sign-in prompt (HTTP Basic) on sites where you turn this on
• Imports passwords from Chrome, KeePassXC or a CSV table

HOW YOUR PASSWORDS ARE PROTECTED
• The vault is encrypted with AES-256-GCM, the key is derived from your master password with Argon2id
• The vault is opened by the Seif app, the extension does not store it in the browser
• No account, no cloud, no ads, no analytics
• Nothing is filled in until you ask
• Open source, MIT license

There is no way to recover a forgotten master password. Keep a backup copy of your vault file.

Available in 10 languages: English, Russian, Ukrainian, German, Spanish, French, Polish, Brazilian Portuguese, Simplified Chinese and Japanese.
```

**Русский**

```text
Сейф — менеджер паролей без сети. Пароли хранятся в одном зашифрованном файле на вашем компьютере, а расширение подставляет их на сайтах.

ВАЖНО: расширение работает только вместе с бесплатной программой Сейф для Windows, Linux или macOS. Сначала установите её: https://github.com/marchenkovma/seif

ЧТО УМЕЕТ
• Подставляет логин и пароль по кнопке или Ctrl+Shift+Y (Command+Shift+Y на Mac)
• Предлагает запись, только если адрес сайта совпал полностью: это помогает не попасться на поддельный сайт
• Придумывает надёжные пароли и сохраняет новые записи
• Ищет по названию, логину, адресу и папке
• Копирует логин или пароль и очищает буфер обмена через 20 секунд
• Может отвечать на окошко входа самого браузера (HTTP Basic) на сайтах, где вы это включите
• Переносит пароли из Chrome, KeePassXC и таблиц CSV

КАК ЗАЩИЩЕНЫ ПАРОЛИ
• База зашифрована AES-256-GCM, ключ получается из мастер-пароля через Argon2id
• Базу открывает программа Сейф, в браузере расширение её не хранит
• Нет учётной записи, облака, рекламы и сбора статистики
• Ничего не подставляется, пока вы не попросите
• Открытый исходный код, лицензия MIT

Забытый мастер-пароль восстановить нельзя. Храните резервную копию файла базы.

Интерфейс на 10 языках: русский, английский, украинский, немецкий, испанский, французский, польский, португальский (Бразилия), китайский (упрощённый) и японский.
```

### Готовые тексты для вкладки Privacy

Проверяющие читают по-английски.

**Single purpose**

> Password manager: stores, finds and fills in the user's sign-in details from the local vault of the Seif desktop app.

**Обоснования разрешений**

| Поле | Текст |
|---|---|
| `activeTab` | Used only after the user opens the popup or presses the keyboard shortcut. Gives the address of the current tab, to find the matching vault entry, and access to fill in the sign-in form on that tab. |
| `scripting` | Runs a small function bundled with the extension on the current tab, at the user's request, to put the chosen username and password into the sign-in form. It also checks whether the page answered with HTTP status 401, to offer automatic sign-in. No remote code is used. |
| `nativeMessaging` | The vault is stored and decrypted by the Seif desktop app on the user's computer. The extension asks the app for entries, saves changes and generates passwords through native messaging. It does not work without the app. |
| `webRequest` | Used only for the onAuthRequired event, to detect that a site is asking for HTTP Basic or Digest sign-in, and for the completed/error events of the same request, to close the sign-in window. Works only on sites where the user has turned on automatic sign-in. Traffic is not read, logged or changed. |
| `webRequestAuthProvider` | Lets the extension answer the browser's HTTP Basic or Digest sign-in prompt with the username and password from the vault, only on sites where the user has turned this on. |
| Доступ к хостам | The only required host is https://seif.invalid/*, a reserved address that can never exist. Chrome needs at least one host permission to register the sign-in listener when the service worker starts. Access to real sites is optional: it is requested at runtime for one site at a time (protocol, host and port), when the user clicks the button that turns on automatic HTTP sign-in for that site, and can be withdrawn in the settings. |

**Удалённый код** — не используется.

**Данные.** Отметьте только **«Данные для аутентификации»** и все три подтверждения внизу.

## Если магазин дал другой идентификатор

Сейф отвечает только расширению со своим идентификатором, поэтому с чужим оно не подключится.

1. В панели откройте **Package** → **View public key** и [скопируйте ключ](https://developer.chrome.com/docs/extensions/reference/manifest/key) одной строкой в поле `key` файла `extension/manifest.json`.
2. Замените старый идентификатор в коде. Найти все места: `git grep -l baogiofdhfdpegpjfaoehlgcpcijlnbj`. Главные — `internal/nativehost/host.go` и `packaging/windows/by.seif.host.json`.
3. Прогоните проверки и выпустите новую версию программы. Только потом публикуйте расширение.

В архив для магазина поле `key` не попадает, `build-store.sh` его убирает.

## Если расширение будет платным

Google не продаёт расширение за вас. Понадобится платёжный сервис, который работает с вашей страной, и проверка покупки в Сейфе. [Правила магазина](https://developer.chrome.com/docs/webstore/program-policies/accepting-payment) требуют:

- ясно написать, что продавец — вы, а не Google;
- показать условия продажи и возврата;
- сказать в описании, если за основные возможности нужно платить.

До выбора цены учтите два обстоятельства:

- **Лицензия MIT разрешает любому собрать и раздавать Сейф бесплатно.** Продавать можно и при ней, но платят тогда скорее за удобство и поддержку.
- **Проверка покупки обычно требует сервера,** а Сейф обещает работать без сети. Её можно заменить файлом лицензии с подписью, который проверяется на компьютере.

Я бы начал с бесплатного расширения и кнопки «Поддержать проект», а платные возможности обдумал, когда появятся пользователи.

## Другие расширения

Для каждого нового расширения повторяются шаги 3–6, а регистрация и оплата — нет. У каждого свои назначение, разрешения, картинки и политика конфиденциальности. Если мест не хватает, запросите ещё в панели разработчика.

Серьёзное нарушение правил в одном расширении может сказаться на всём аккаунте, поэтому пробные и спорные расширения не стоит держать рядом с менеджером паролей.
