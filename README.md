# Imperial Raiders Updater

A small Windows program that installs and updates the World of Warcraft addon [Imperial Raiders EPGP](https://github.com/ju-rodrig/ImperialRaidersEPGP). One file, nothing to install.

*Actualiza el addon Imperial Raiders EPGP con doble clic. Las instrucciones en español están abajo.*

## How to use

1. Download `ImperialRaidersUpdater.exe` from [Releases](https://github.com/ju-rodrig/ImperialRaidersUpdater/releases).
2. Open it. It finds WoW, downloads the newest version and installs it.
3. If WoW was open, type `/reload` in the chat.

Open it again whenever you want to check for a new version. Betas are included.

Windows may say "Windows protected your PC", because the program is not signed. Choose **More info**, then **Run anyway**.

## What it does, and what it does not

- It only changes the folder `Interface/AddOns/ImperialRaidersEPGP`. Your settings and your other addons are not touched.
- It checks that the download is exactly the file published on GitHub.
- If something fails, the version you had stays in place.
- It only talks to GitHub, sends no personal data and does not start with Windows.
- It does not update itself.

## Cómo se usa

1. Descarga `ImperialRaidersUpdater.exe` desde [Releases](https://github.com/ju-rodrig/ImperialRaidersUpdater/releases).
2. Ábrelo. Encuentra WoW, descarga la versión más nueva y la instala.
3. Si tenías WoW abierto, escribe `/reload` en el chat.

Si Windows muestra «Windows protegió su PC», es porque el programa no está firmado: elige **Más información** y luego **Ejecutar de todas formas**.

## Build

```
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o ImperialRaidersUpdater.exe .
```

Go 1.22 or newer, no other dependencies. `go test ./...` runs the tests.

[MIT](LICENSE) license. World of Warcraft is a trademark of Blizzard Entertainment. This program is not affiliated with or endorsed by Blizzard.
