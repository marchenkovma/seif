<div align="center">

<img src="../../assets/seif-256.png" width="112" alt="">

# Seif

Um gerenciador de senhas sem rede e sem nuvem.<br>Todas as suas senhas ficam em um único arquivo criptografado no seu computador.

[![build](https://github.com/marchenkovma/seif/actions/workflows/build.yml/badge.svg)](https://github.com/marchenkovma/seif/actions/workflows/build.yml)
[![MIT](https://img.shields.io/badge/license-MIT-1f6b52)](../../LICENSE)
![Windows, Linux, macOS](https://img.shields.io/badge/Windows%20%C2%B7%20Linux%20%C2%B7%20macOS-1f6b52)

<a href="#início-rápido">Início rápido</a> · <a href="#baixar">Baixar</a> · <a href="#extensão-do-chrome">Extensão do Chrome</a> · <a href="#segurança">Segurança</a> · <a href="../GUIDE.en.md">Guia (em inglês)</a> · <a href="https://marchenkovma.github.io/seif/en/">marchenkovma.github.io/seif</a>

<sub><a href="../../README.md">Русский</a> · <a href="README.en.md">English</a> · <a href="README.uk.md">Українська</a> · <a href="README.de.md">Deutsch</a> · <a href="README.es.md">Español</a> · <a href="README.fr.md">Français</a> · <a href="README.pl.md">Polski</a> · <b>Português (Brasil)</b> · <a href="README.zh-CN.md">简体中文</a> · <a href="README.ja.md">日本語</a></sub>

<img src="../../docs/images/hero-en.png" width="860" alt="A janela do Seif e a extensão do Chrome">

<a href="https://marchenkovma.github.io/seif/en/?play#video"><img src="../../docs/images/demo-en.webp" width="860" alt="Ver o vídeo (1 minuto, em inglês)"></a>

<a href="https://marchenkovma.github.io/seif/en/?play#video">Ver o vídeo (1 minuto, em inglês)</a>

</div>

## Início rápido

1. **Instale o Seif.** Baixe o arquivo da [versão mais recente](https://github.com/marchenkovma/seif/releases/latest): `Seif-Setup-….exe` para Windows, `Seif-…-macos.dmg` para Mac, `.deb` ou `.rpm` para Linux. O sistema avisará sobre um desenvolvedor desconhecido: o que clicar no [Windows](../GUIDE.en.md#windows-10-and-11) e no [Mac](../GUIDE.en.md#macos-12-and-later).
2. **Crie a base.** Abra o Seif e escolha uma senha mestra. Lembre-se dela: não é possível recuperá-la.
3. **Adicione a extensão.** Instale-a pela [Chrome Web Store](https://chromewebstore.google.com/detail/gmmcfifckelcfdcngcamkcjehdhcecof). No Mac, clique também em “Configurações” → “Conectar” no Seif e reinicie o Chrome. No Windows e no Linux, a instalação faz isso.
4. **Entre em um site.** Salve uma entrada com o endereço do site, abra-o e pressione <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>Y</kbd> (no Mac, <kbd>Command</kbd>+<kbd>Shift</kbd>+<kbd>Y</kbd>).

## O que ele faz

- **Um arquivo.** Você pode copiar o `notes.dat` para um pendrive ou para a nuvem: sem a senha mestra ele não serve para nada.
- **Sem rede.** Sem conta, sem servidor e sem estatísticas.
- **Janela, console e Chrome.** Os três usam a mesma base, até ao mesmo tempo.
- **Preenchimento de formulários.** Por um botão ou Ctrl+Shift+Y, e só se o endereço do site for exatamente o do registro.
- **Senhas fortes.** O Seif cria as senhas e apaga o que você copiou da área de transferência após 20 segundos.
- **Mudança fácil.** Importação do Google Chrome, do KeePassXC e de qualquer tabela CSV.
- **10 idiomas.** O Seif segue o idioma do sistema; você pode escolher outro nas configurações.

> [!IMPORTANT]
> O Seif não foi auditado por especialistas independentes em segurança. Guarde uma cópia da base e decida se ele serve para as suas senhas.

## Baixar

Os arquivos estão na [versão mais recente](https://github.com/marchenkovma/seif/releases/latest).

| Sistema | Arquivo | Observação |
|---|---|---|
| **Windows 10 e 11** | `Seif-Setup-….exe` | instalador, sem direitos de administrador |
| | `Seif-…-portable.zip` | sem instalação, por exemplo em um pendrive |
| **Linux** | `seif-…-linux-….deb`, `.rpm`, `.tar.gz` | para amd64 e arm64, requer WebKitGTK |
| **macOS** | `Seif-…-macos.dmg` | Apple Silicon e Intel |

Os arquivos ainda não são assinados, por isso o Windows e o macOS avisarão sobre um desenvolvedor desconhecido. O [guia](../GUIDE.en.md#installation) explica o que fazer e como conferir a soma de verificação.

## Extensão do Chrome

A extensão funciona por meio do programa: a base e a chave ficam nele, não no navegador. Também é possível carregar a extensão de uma pasta, sem a loja: [como fazer](../GUIDE.en.md#installing-without-the-store).

## Console

Para buscar, é só digitar. Enter copia a senha, Ctrl+B o usuário e F1 mostra todas as teclas.

<img src="../../docs/images/console-en.png" width="720" alt="Console">

## Segurança

- A chave é derivada da senha mestra com Argon2id: 256 MiB de memória, 3 passagens, 4 threads.
- A base é criptografada com AES-256-GCM. Se um único byte do arquivo mudar, o Seif se recusa a abri-lo.
- A base é bloqueada após 5 minutos de inatividade.

Uma senha mestra esquecida não pode ser recuperada. O [guia](../GUIDE.en.md#what-seif-does-not-protect-from) lista com franqueza do que o Seif não protege. O que é verificado automaticamente e como verificar os arquivos: [segurança](../../SECURITY.md#english).

Encontrou uma vulnerabilidade? [Avise em particular](https://github.com/marchenkovma/seif/security/advisories/new).

## Desenvolvimento

A compilação, os testes e as traduções estão descritos no [guia do desenvolvedor](../DEVELOPMENT.md) (em russo).

## Licença

[MIT](../../LICENSE)
