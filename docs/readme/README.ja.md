<div align="center">

<img src="../../assets/seif-256.png" width="112" alt="">

# Seif

ネットワークもクラウドも使わないパスワードマネージャー。<br>すべてのパスワードは、お使いのパソコンにある 1 つの暗号化ファイルに保存されます。

[![build](https://github.com/marchenkovma/seif/actions/workflows/build.yml/badge.svg)](https://github.com/marchenkovma/seif/actions/workflows/build.yml)
[![MIT](https://img.shields.io/badge/license-MIT-1f6b52)](../../LICENSE)
![Windows, Linux, macOS](https://img.shields.io/badge/Windows%20%C2%B7%20Linux%20%C2%B7%20macOS-1f6b52)

<a href="#クイックスタート">クイックスタート</a> · <a href="#ダウンロード">ダウンロード</a> · <a href="#chrome-拡張機能">Chrome 拡張機能</a> · <a href="#セキュリティ">セキュリティ</a> · <a href="../GUIDE.en.md">ガイド（英語）</a> · <a href="https://marchenkovma.github.io/seif/en/">marchenkovma.github.io/seif</a>

<sub><a href="../../README.md">Русский</a> · <a href="README.en.md">English</a> · <a href="README.uk.md">Українська</a> · <a href="README.de.md">Deutsch</a> · <a href="README.es.md">Español</a> · <a href="README.fr.md">Français</a> · <a href="README.pl.md">Polski</a> · <a href="README.pt-BR.md">Português (Brasil)</a> · <a href="README.zh-CN.md">简体中文</a> · <b>日本語</b></sub>

<img src="../../docs/images/hero-en.png" width="860" alt="Seif のウィンドウと Chrome 拡張機能">

<a href="https://marchenkovma.github.io/seif/en/?play#video"><img src="../../docs/images/demo-en.webp" width="860" alt="紹介動画を見る（1 分、英語）"></a>

<a href="https://marchenkovma.github.io/seif/en/?play#video">紹介動画を見る（1 分、英語）</a>

</div>

## クイックスタート

1. **Seif をインストールします。** [最新リリース](https://github.com/marchenkovma/seif/releases/latest)からファイルをダウンロードします。Windows は `Seif-Setup-….exe`、Mac は `Seif-…-macos.dmg`、Linux は `.deb` または `.rpm` です。開発元が不明という警告が出ます。対処方法は [Windows](../GUIDE.en.md#windows-10-and-11) と [Mac](../GUIDE.en.md#macos-12-and-later) の説明をご覧ください。
2. **保管庫を作成します。** Seif を開き、マスターパスワードを決めます。忘れると復元できません。
3. **拡張機能を追加します。** [Chrome Web Store](https://chromewebstore.google.com/detail/gmmcfifckelcfdcngcamkcjehdhcecof) からインストールします。Mac では、さらに Seif の「設定」→「接続」を押し、Chrome を再起動します。Windows と Linux ではインストール時に設定されます。
4. **サイトにログインします。** サイトのアドレスを入れた項目を保存し、サイトを開いて <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>Y</kbd>（Mac では <kbd>Command</kbd>+<kbd>Shift</kbd>+<kbd>Y</kbd>）を押します。

## できること

- **ファイルは 1 つ**：`notes.dat` は USB メモリやクラウドにコピーできます。マスターパスワードがなければ役に立ちません。
- **オフライン**：アカウントもサーバーも統計の収集もありません。
- **ウィンドウ、コンソール、Chrome**：3 つとも同じ保管庫を使い、同時に使うこともできます。
- **フォームへの入力**：ボタンまたは Ctrl+Shift+Y で入力します。サイトのアドレスが項目と完全に一致する場合だけです。
- **強力なパスワード**：Seif が生成し、コピーした内容は 20 秒後にクリップボードから消去します。
- **かんたんな移行**：Google Chrome、KeePassXC、任意の CSV 表から取り込めます。
- **10 言語**：システムの言語を使います。設定で別の言語を選べます。

> [!IMPORTANT]
> Seif は独立したセキュリティ専門家による監査を受けていません。保管庫のコピーを取り、ご自分のパスワードに適しているかどうかをご判断ください。

## ダウンロード

ファイルは[最新リリース](https://github.com/marchenkovma/seif/releases/latest)からダウンロードできます。

| システム | ファイル | 備考 |
|---|---|---|
| **Windows 10 / 11** | `Seif-Setup-….exe` | インストーラー、管理者権限は不要 |
| | `Seif-…-portable.zip` | インストール不要、USB メモリでも使用可能 |
| **Linux** | `seif-…-linux-….deb`, `.rpm`, `.tar.gz` | amd64 と arm64 用、WebKitGTK が必要 |
| **macOS** | `Seif-…-macos.dmg` | Apple Silicon と Intel |

ファイルはまだ署名されていないため、Windows と macOS は開発元が不明だと警告します。対処方法とチェックサムの確認方法は[ガイド](../GUIDE.en.md#installation)をご覧ください。

## Chrome 拡張機能

拡張機能はプログラムを通して動作します。保管庫と鍵はブラウザーではなくプログラムに残ります。 ストアを使わずに、フォルダーから拡張機能を読み込むこともできます：[手順](../GUIDE.en.md#installing-without-the-store)。

## コンソール

入力するだけで検索できます。Enter でパスワード、Ctrl+B でユーザー名をコピーし、F1 ですべてのキーを表示します。

<img src="../../docs/images/console-en.png" width="720" alt="コンソール">

## セキュリティ

- 鍵は Argon2id でマスターパスワードから生成します（メモリ 256 MiB、3 パス、4 スレッド）。
- 保管庫は AES-256-GCM で暗号化されています。1 バイトでも変更されていると、Seif はファイルを開きません。
- 5 分間操作がないと、保管庫はロックされます。

忘れたマスターパスワードは復元できません。Seif が守れないものは[ガイド](../GUIDE.en.md#what-seif-does-not-protect-from)に正直に記載しています。自動で確認している内容と、ファイルを自分で検証する方法は[セキュリティ](../../SECURITY.md#english)をご覧ください。

脆弱性を見つけた場合は、[非公開でご報告ください](https://github.com/marchenkovma/seif/security/advisories/new)。

## 開発

ビルド、テスト、翻訳の追加は[開発者ガイド](../DEVELOPMENT.md)（ロシア語）で説明しています。

## ライセンス

[MIT](../../LICENSE)
