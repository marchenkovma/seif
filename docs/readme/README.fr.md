<div align="center">

<img src="../../assets/seif-256.png" width="112" alt="">

# Seif

Un gestionnaire de mots de passe sans réseau ni cloud.<br>Tous vos mots de passe tiennent dans un seul fichier chiffré sur votre ordinateur.

[![build](https://github.com/marchenkovma/seif/actions/workflows/build.yml/badge.svg)](https://github.com/marchenkovma/seif/actions/workflows/build.yml)
[![MIT](https://img.shields.io/badge/license-MIT-1f6b52)](../../LICENSE)
![Windows, Linux, macOS](https://img.shields.io/badge/Windows%20%C2%B7%20Linux%20%C2%B7%20macOS-1f6b52)

<a href="#démarrage-rapide">Démarrage rapide</a> · <a href="#télécharger">Télécharger</a> · <a href="#extension-chrome">Extension Chrome</a> · <a href="#sécurité">Sécurité</a> · <a href="../GUIDE.en.md">Guide (en anglais)</a> · <a href="https://marchenkovma.github.io/seif/en/">marchenkovma.github.io/seif</a>

<sub><a href="../../README.md">Русский</a> · <a href="README.en.md">English</a> · <a href="README.uk.md">Українська</a> · <a href="README.de.md">Deutsch</a> · <a href="README.es.md">Español</a> · <b>Français</b> · <a href="README.pl.md">Polski</a> · <a href="README.pt-BR.md">Português (Brasil)</a> · <a href="README.zh-CN.md">简体中文</a> · <a href="README.ja.md">日本語</a></sub>

<img src="../../docs/images/hero-en.png" width="860" alt="La fenêtre de Seif et l’extension Chrome">

<a href="https://marchenkovma.github.io/seif/en/?play#video"><img src="../../docs/images/demo-en.webp" width="860" alt="Voir la vidéo (1 minute, en anglais)"></a>

<a href="https://marchenkovma.github.io/seif/en/?play#video">Voir la vidéo (1 minute, en anglais)</a>

</div>

## Démarrage rapide

1. **Installez Seif.** Téléchargez le fichier de la [dernière version](https://github.com/marchenkovma/seif/releases/latest) : `Seif-Setup-….exe` pour Windows, `Seif-…-macos.dmg` pour Mac, `.deb` ou `.rpm` pour Linux. Le système signalera un développeur inconnu : que faire sous [Windows](../GUIDE.en.md#windows-10-and-11) et sur [Mac](../GUIDE.en.md#macos-12-and-later).
2. **Créez la base.** Ouvrez Seif et choisissez un mot de passe maître. Retenez-le : il est impossible de le récupérer.
3. **Ajoutez l’extension.** Installez-la depuis le [Chrome Web Store](https://chromewebstore.google.com/detail/gmmcfifckelcfdcngcamkcjehdhcecof). Sur Mac, cliquez aussi sur « Paramètres » → « Connecter » dans Seif et redémarrez Chrome. Sous Windows et Linux, l’installation s’en charge.
4. **Connectez-vous à un site.** Enregistrez une entrée avec l’adresse du site, ouvrez-le et appuyez sur <kbd>Ctrl</kbd>+<kbd>Maj</kbd>+<kbd>Y</kbd> (sur Mac, <kbd>Command</kbd>+<kbd>Shift</kbd>+<kbd>Y</kbd>).

## Ce que fait Seif

- **Un seul fichier.** Copiez `notes.dat` sur une clé USB ou dans le cloud : sans le mot de passe maître, il est inutilisable.
- **Hors ligne.** Ni compte, ni serveur, ni statistiques.
- **Fenêtre, console et Chrome.** Les trois utilisent la même base, même en même temps.
- **Remplissage des formulaires.** Par un bouton ou Ctrl+Maj+Y, et seulement si l’adresse du site correspond entièrement à celle de l’entrée.
- **Mots de passe robustes.** Seif les génère et efface ce que vous avez copié du presse-papiers après 20 secondes.
- **Transfert facile.** Import depuis Google Chrome, KeePassXC et tout tableau CSV.
- **10 langues.** Seif suit la langue du système ; vous pouvez en choisir une autre dans les paramètres.

> [!IMPORTANT]
> Seif n’a pas été audité par des experts en sécurité indépendants. Gardez une copie de la base et jugez vous-même s’il convient à vos mots de passe.

## Télécharger

Les fichiers se trouvent dans la [dernière version](https://github.com/marchenkovma/seif/releases/latest).

| Système | Fichier | Remarque |
|---|---|---|
| **Windows 10 et 11** | `Seif-Setup-….exe` | programme d’installation, sans droits d’administrateur |
| | `Seif-…-portable.zip` | sans installation, par exemple depuis une clé USB |
| **Linux** | `seif-…-linux-….deb`, `.rpm`, `.tar.gz` | pour amd64 et arm64, nécessite WebKitGTK |
| **macOS** | `Seif-…-macos.dmg` | Apple Silicon et Intel |

Les fichiers ne sont pas encore signés : Windows et macOS signaleront un développeur inconnu. Le [guide](../GUIDE.en.md#installation) explique quoi faire et comment vérifier la somme de contrôle.

## Extension Chrome

L’extension passe par le programme : la base et la clé y restent, pas dans le navigateur. Vous pouvez aussi charger l’extension depuis un dossier, sans passer par la boutique : [mode d’emploi](../GUIDE.en.md#installing-without-the-store).

## Console

Pour chercher, tapez simplement. Entrée copie le mot de passe, Ctrl+B l’identifiant, F1 affiche toutes les touches.

<img src="../../docs/images/console-en.png" width="720" alt="Console">

## Sécurité

- La clé est dérivée du mot de passe maître avec Argon2id : 256 Mio de mémoire, 3 passes, 4 threads.
- La base est chiffrée avec AES-256-GCM. Si un seul octet du fichier a changé, Seif refuse de l’ouvrir.
- La base se verrouille après 5 minutes d’inactivité.

Un mot de passe maître oublié est irrécupérable. Le [guide](../GUIDE.en.md#what-seif-does-not-protect-from) énumère franchement ce dont Seif ne protège pas. Ce qui est vérifié automatiquement et comment vérifier les fichiers vous-même : [sécurité](../../SECURITY.md#english).

Vous avez trouvé une faille ? [Signalez-la en privé](https://github.com/marchenkovma/seif/security/advisories/new).

## Développement

La compilation, les tests et l’ajout de traductions sont décrits dans le [guide du développeur](../DEVELOPMENT.md) (en russe).

## Licence

[MIT](../../LICENSE)
