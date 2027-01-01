<div align="center">

<img src="../../assets/seif-256.png" width="112" alt="">

# Seif

Un gestionnaire de mots de passe sans réseau ni cloud.<br>Tous vos mots de passe tiennent dans un seul fichier chiffré sur votre ordinateur.

[![build](https://github.com/marchenkovma/seif/actions/workflows/build.yml/badge.svg)](https://github.com/marchenkovma/seif/actions/workflows/build.yml)
[![MIT](https://img.shields.io/badge/license-MIT-1f6b52)](../../LICENSE)
![Windows, Linux, macOS](https://img.shields.io/badge/Windows%20%C2%B7%20Linux%20%C2%B7%20macOS-1f6b52)

<a href="#télécharger">Télécharger</a> · <a href="#extension-chrome">Extension Chrome</a> · <a href="#sécurité">Sécurité</a> · <a href="../guides/user/guide.en.md">Guide (en anglais)</a> · <a href="https://marchenkovma.github.io/seif/en/">marchenkovma.github.io/seif</a>

<sub><a href="../../README.md">Русский</a> · <a href="README.en.md">English</a> · <a href="README.uk.md">Українська</a> · <a href="README.de.md">Deutsch</a> · <a href="README.es.md">Español</a> · <b>Français</b> · <a href="README.pl.md">Polski</a> · <a href="README.pt-BR.md">Português (Brasil)</a> · <a href="README.zh-CN.md">简体中文</a> · <a href="README.ja.md">日本語</a></sub>

<img src="../../docs/images/hero-en.png" width="860" alt="La fenêtre de Seif et l’extension Chrome">

<a href="https://marchenkovma.github.io/seif/en/?play#video"><img src="../../docs/images/video-play.jpg" width="860" alt="Voir la vidéo (1 minute, en russe)"></a>

<a href="https://marchenkovma.github.io/seif/en/?play#video">Voir la vidéo (1 minute, en russe)</a>

</div>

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

La première version est en préparation. Les fichiers paraîtront sur la page [Releases](https://github.com/marchenkovma/seif/releases).

| Système | Fichier | Remarque |
|---|---|---|
| **Windows 10 et 11** | `Seif-Setup-….exe` | programme d’installation, sans droits d’administrateur |
| | `Seif-…-portable.zip` | sans installation, par exemple depuis une clé USB |
| **Linux** | `seif-…-linux-….deb`, `.rpm`, `.tar.gz` | pour amd64 et arm64, nécessite WebKitGTK |
| **macOS** | `Seif-…-macos.dmg` | Apple Silicon et Intel |

Les fichiers ne sont pas encore signés : Windows et macOS signaleront un développeur inconnu. Le [guide](../guides/user/guide.en.md#installation) explique quoi faire et comment vérifier la somme de contrôle.

## Extension Chrome

L’extension passe par le programme : la base et la clé y restent, pas dans le navigateur.

1. Connectez Chrome : par une case du programme d’installation sous Windows, depuis les paramètres sur Mac. Sous Linux, le paquet s’en charge.
2. Ouvrez `chrome://extensions`, activez le mode développeur et chargez l’extension non empaquetée.
3. Choisissez le dossier `extension`. Le [guide](../guides/user/guide.en.md#chrome-extension) indique où il se trouve.

## Console

Pour chercher, tapez simplement. Entrée copie le mot de passe, Ctrl+B l’identifiant, F1 affiche toutes les touches.

<img src="../../docs/images/console-en.png" width="720" alt="Console">

## Sécurité

- La clé est dérivée du mot de passe maître avec Argon2id : 256 Mio de mémoire, 3 passes, 4 threads.
- La base est chiffrée avec AES-256-GCM. Si un seul octet du fichier a changé, Seif refuse de l’ouvrir.
- La base se verrouille après 5 minutes d’inactivité.

Un mot de passe maître oublié est irrécupérable. Le [guide](../guides/user/guide.en.md#what-seif-does-not-protect-from) énumère franchement ce dont Seif ne protège pas.

Vous avez trouvé une faille ? [Signalez-la en privé](https://github.com/marchenkovma/seif/security/advisories/new).

## Développement

La compilation, les tests et l’ajout de traductions sont décrits dans [docs/DEVELOPMENT.md](../DEVELOPMENT.md) (en russe).

## Licence

[MIT](../../LICENSE)
