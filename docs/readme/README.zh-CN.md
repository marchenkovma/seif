<div align="center">

<img src="../../assets/seif-256.png" width="112" alt="">

# Seif

无需联网、不用云端的密码管理器。<br>所有密码都保存在您电脑上的一个加密文件中。

[![build](https://github.com/marchenkovma/seif/actions/workflows/build.yml/badge.svg)](https://github.com/marchenkovma/seif/actions/workflows/build.yml)
[![MIT](https://img.shields.io/badge/license-MIT-1f6b52)](../../LICENSE)
![Windows, Linux, macOS](https://img.shields.io/badge/Windows%20%C2%B7%20Linux%20%C2%B7%20macOS-1f6b52)

<a href="#快速开始">快速开始</a> · <a href="#下载">下载</a> · <a href="#chrome-扩展程序">Chrome 扩展程序</a> · <a href="#安全性">安全性</a> · <a href="../GUIDE.en.md">使用指南（英文）</a> · <a href="https://marchenkovma.github.io/seif/en/">marchenkovma.github.io/seif</a>

<sub><a href="../../README.md">Русский</a> · <a href="README.en.md">English</a> · <a href="README.uk.md">Українська</a> · <a href="README.de.md">Deutsch</a> · <a href="README.es.md">Español</a> · <a href="README.fr.md">Français</a> · <a href="README.pl.md">Polski</a> · <a href="README.pt-BR.md">Português (Brasil)</a> · <b>简体中文</b> · <a href="README.ja.md">日本語</a></sub>

<img src="../../docs/images/hero-en.png" width="860" alt="Seif 窗口和 Chrome 扩展程序">

<a href="https://marchenkovma.github.io/seif/en/?play#video"><img src="../../docs/images/demo-en.webp" width="860" alt="观看演示视频（1 分钟，英语）"></a>

<a href="https://marchenkovma.github.io/seif/en/?play#video">观看演示视频（1 分钟，英语）</a>

</div>

## 快速开始

1. **安装 Seif。** 从[最新版本](https://github.com/marchenkovma/seif/releases/latest)页面下载文件：Windows 选 `Seif-Setup-….exe`，Mac 选 `Seif-…-macos.dmg`，Linux 选 `.deb` 或 `.rpm`。系统会提示开发者未知，处理方法见 [Windows](../GUIDE.en.md#windows-10-and-11) 和 [Mac](../GUIDE.en.md#macos-12-and-later) 说明。
2. **创建密码库。** 打开 Seif 并设置主密码。请牢记：主密码无法找回。
3. **添加扩展程序。** 从 [Chrome Web Store](https://chromewebstore.google.com/detail/gmmcfifckelcfdcngcamkcjehdhcecof) 安装。在 Mac 上，还需在 Seif 中点击“设置”→“连接”，然后重启 Chrome。Windows 和 Linux 在安装时会自动完成。
4. **登录网站。** 保存一条带网址的记录，打开该网站，按 <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>Y</kbd>（Mac 上按 <kbd>Command</kbd>+<kbd>Shift</kbd>+<kbd>Y</kbd>）。

## 主要功能

- **只有一个文件**：可以把 `notes.dat` 复制到 U 盘或云盘：没有主密码，它毫无用处。
- **完全离线**：没有账号，没有服务器，也不收集统计数据。
- **窗口、命令行和 Chrome**：三者使用同一个密码库，还可以同时使用。
- **填写表单**：点击按钮或按 Ctrl+Shift+Y，并且仅在网站地址与条目地址完全一致时才会填写。
- **强密码**：Seif 可以为您生成密码，并在 20 秒后从剪贴板清除复制的内容。
- **轻松迁移**：可从 Google Chrome、KeePassXC 和任意 CSV 表格导入。
- **10 种语言**：默认使用系统语言，也可以在设置中选择其他语言。

> [!IMPORTANT]
> Seif 尚未经过独立安全专家的审计。请保留密码库的副本，并自行判断它是否适合保存您的密码。

## 下载

文件请在[最新版本](https://github.com/marchenkovma/seif/releases/latest)页面下载。

| 系统 | 文件 | 说明 |
|---|---|---|
| **Windows 10 和 11** | `Seif-Setup-….exe` | 安装程序，无需管理员权限 |
| | `Seif-…-portable.zip` | 免安装，例如可在 U 盘上使用 |
| **Linux** | `seif-…-linux-….deb`, `.rpm`, `.tar.gz` | 支持 amd64 和 arm64，需要 WebKitGTK |
| **macOS** | `Seif-…-macos.dmg` | Apple Silicon 和 Intel |

文件尚未签名，因此 Windows 和 macOS 会提示开发者未知。如何处理以及如何核对校验和，请参阅[使用指南](../GUIDE.en.md#installation)。

## Chrome 扩展程序

扩展程序通过本机程序工作：密码库和密钥都留在程序中，而不在浏览器里。 也可以不通过商店，从文件夹加载扩展程序：[操作方法](../GUIDE.en.md#installing-without-the-store)。

## 命令行

直接输入即可搜索。Enter 复制密码，Ctrl+B 复制用户名，F1 显示所有按键。

<img src="../../docs/images/console-en.png" width="720" alt="命令行">

## 安全性

- 密钥由主密码通过 Argon2id 生成：256 MiB 内存、3 次迭代、4 个线程。
- 密码库使用 AES-256-GCM 加密。文件中只要有一个字节被改动，Seif 就会拒绝打开。
- 5 分钟无操作后，密码库会自动锁定。

忘记主密码后无法恢复。[使用指南](../GUIDE.en.md#what-seif-does-not-protect-from)如实列出了 Seif 不能防范的情况。自动检查的内容以及如何自行验证文件，请参阅[安全说明](../../SECURITY.md#english)。

发现漏洞？请[私下报告](https://github.com/marchenkovma/seif/security/advisories/new)。

## 开发

构建、测试和添加翻译的方法见[开发者指南](../DEVELOPMENT.md)（俄语）。

## 许可证

[MIT](../../LICENSE)
