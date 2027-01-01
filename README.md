# Imperial Raiders Updater

A small Windows program that installs and updates the World of Warcraft addon [Imperial Raiders EPGP](https://github.com/ju-rodrig/ImperialRaidersEPGP). One file, nothing to install.

*Actualiza el addon Imperial Raiders EPGP con doble clic. Las instrucciones en español están abajo.*

## How to use

1. Download `ImperialRaidersUpdater.exe` from [Releases](https://github.com/ju-rodrig/ImperialRaidersUpdater/releases).
2. Open it. It finds WoW, downloads the newest version and installs it. If it cannot find WoW, it asks for the folder.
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
2. Ábrelo. Encuentra WoW, descarga la versión más nueva y la instala. Si no lo encuentra, te pide la carpeta.
3. Si tenías WoW abierto, escribe `/reload` en el chat.

Si Windows muestra «Windows protegió su PC», es porque el programa no está firmado: elige **Más información** y luego **Ejecutar de todas formas**.

## Build

```
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -H windowsgui" -o ImperialRaidersUpdater.exe .
```

Go 1.22 or newer. `go test ./...` runs the tests, and `ImperialRaidersUpdater.exe --console` works without a window. The icon and version in `rsrc_windows_amd64.syso` come from `winres/`, with `go run github.com/tc-hib/go-winres@v0.3.3 make --arch amd64`.

Font: Fira Sans Condensed, [SIL Open Font License](art/OFL.txt).

[MIT](LICENSE) license. World of Warcraft is a trademark of Blizzard Entertainment. This program is not affiliated with or endorsed by Blizzard.
