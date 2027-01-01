<div align="center">

<img src="../../assets/seif-256.png" width="112" alt="">

# Seif

Un gestor de contraseñas sin red y sin nube.<br>Todas tus contraseñas están en un solo archivo cifrado en tu ordenador.

[![build](https://github.com/marchenkovma/seif/actions/workflows/build.yml/badge.svg)](https://github.com/marchenkovma/seif/actions/workflows/build.yml)
[![MIT](https://img.shields.io/badge/license-MIT-1f6b52)](../../LICENSE)
![Windows, Linux, macOS](https://img.shields.io/badge/Windows%20%C2%B7%20Linux%20%C2%B7%20macOS-1f6b52)

<a href="#descargar">Descargar</a> · <a href="#extensión-de-chrome">Extensión de Chrome</a> · <a href="#seguridad">Seguridad</a> · <a href="../guides/user/guide.en.md">Guía (en inglés)</a> · <a href="https://marchenkovma.github.io/seif/en/">marchenkovma.github.io/seif</a>

<sub><a href="../../README.md">Русский</a> · <a href="README.en.md">English</a> · <a href="README.uk.md">Українська</a> · <a href="README.de.md">Deutsch</a> · <b>Español</b> · <a href="README.fr.md">Français</a> · <a href="README.pl.md">Polski</a> · <a href="README.pt-BR.md">Português (Brasil)</a> · <a href="README.zh-CN.md">简体中文</a> · <a href="README.ja.md">日本語</a></sub>

<img src="../../docs/images/hero-en.png" width="860" alt="La ventana de Seif y la extensión de Chrome">

<a href="https://marchenkovma.github.io/seif/en/?play#video"><img src="../../docs/images/video-play.jpg" width="860" alt="Ver el vídeo (1 minuto, en ruso)"></a>

<a href="https://marchenkovma.github.io/seif/en/?play#video">Ver el vídeo (1 minuto, en ruso)</a>

</div>

## Qué ofrece

- **Un solo archivo.** Puedes copiar `notes.dat` a una memoria USB o a la nube: sin la contraseña maestra no sirve de nada.
- **Sin conexión.** Sin cuenta, sin servidor y sin estadísticas.
- **Ventana, consola y Chrome.** Los tres trabajan con la misma base, incluso a la vez.
- **Relleno de formularios.** Con un botón o Ctrl+Shift+Y, y solo si la dirección del sitio coincide por completo con la de la entrada.
- **Contraseñas seguras.** Seif las genera y borra lo copiado del portapapeles a los 20 segundos.
- **Mudanza sencilla.** Importa desde Google Chrome, KeePassXC y cualquier tabla CSV.
- **10 idiomas.** Seif usa el idioma del sistema; puedes elegir otro en los ajustes.

> [!IMPORTANT]
> Ningún experto independiente en seguridad ha auditado Seif. Guarda una copia de la base y decide si es adecuado para tus contraseñas.

## Descargar

La primera versión está en preparación. Los archivos aparecerán en la página [Releases](https://github.com/marchenkovma/seif/releases).

| Sistema | Archivo | Nota |
|---|---|---|
| **Windows 10 y 11** | `Seif-Setup-….exe` | instalador, sin permisos de administrador |
| | `Seif-…-portable.zip` | sin instalación, por ejemplo desde una memoria USB |
| **Linux** | `seif-…-linux-….deb`, `.rpm`, `.tar.gz` | para amd64 y arm64, necesita WebKitGTK |
| **macOS** | `Seif-…-macos.dmg` | Apple Silicon e Intel |

Los archivos aún no están firmados, por lo que Windows y macOS avisarán de un desarrollador desconocido. La [guía](../guides/user/guide.en.md#installation) explica qué hacer y cómo comprobar la suma de verificación.

## Extensión de Chrome

La extensión funciona a través del programa: la base y la clave se quedan en él, no en el navegador.

1. Conecta Chrome: en Windows con una casilla del instalador y en Mac desde los ajustes. En Linux lo hace el paquete.
2. Abre `chrome://extensions`, activa el modo de desarrollador y carga la extensión descomprimida.
3. Elige la carpeta `extension`. La [guía](../guides/user/guide.en.md#chrome-extension) indica dónde está.

## Consola

Para buscar, simplemente escribe. Enter copia la contraseña, Ctrl+B el usuario y F1 muestra todas las teclas.

<img src="../../docs/images/console-en.png" width="720" alt="Consola">

## Seguridad

- La clave se obtiene de la contraseña maestra con Argon2id: 256 MiB de memoria, 3 pasadas, 4 hilos.
- La base está cifrada con AES-256-GCM. Si cambia un solo byte del archivo, Seif se niega a abrirlo.
- La base se bloquea tras 5 minutos de inactividad.

Una contraseña maestra olvidada no se puede recuperar. La [guía](../guides/user/guide.en.md#what-seif-does-not-protect-from) enumera con franqueza de qué no protege Seif.

¿Has encontrado una vulnerabilidad? [Comunícala en privado](https://github.com/marchenkovma/seif/security/advisories/new).

## Desarrollo

La compilación, las pruebas y las traducciones se describen en [docs/DEVELOPMENT.md](../DEVELOPMENT.md) (en ruso).

## Licencia

[MIT](../../LICENSE)
