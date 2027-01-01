// Imperial Raiders Updater installs or updates one World of Warcraft addon,
// Imperial Raiders EPGP, from its GitHub releases. Open it and it does the rest.
package main

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const addon = "ImperialRaidersEPGP"

var spanish = systemSpanish()

func say(english, es string, args ...any) string {
	if spanish {
		english = es
	}
	return fmt.Sprintf(english, args...)
}

func main() {
	keys := bufio.NewReader(os.Stdin)
	fmt.Print("Imperial Raiders Updater\n\n")
	code := 0
	if err := run(keys); err != nil {
		fmt.Println("\n" + explain(err))
		code = 1
	}
	fmt.Print("\n" + say("Press Enter to close.", "Pulsa Enter para cerrar."))
	keys.ReadString('\n')
	os.Exit(code)
}

func run(keys *bufio.Reader) error {
	game, err := askGame(keys)
	if err != nil {
		return err
	}
	fmt.Println("WoW: " + game)

	addons := filepath.Join(game, "Interface", "AddOns")
	have := installedVersion(filepath.Join(addons, addon))
	fmt.Println(say("Looking for a new version...", "Buscando una versión nueva..."))
	latest, err := latestRelease()
	if err != nil {
		return err
	}
	if have != "" && !newer(latest.version, have) {
		fmt.Println(say("Imperial Raiders EPGP %s is up to date.", "Imperial Raiders EPGP %s está al día.", have))
		return nil
	}
	data, err := download(latest)
	if err != nil {
		return err
	}
	if err := install(addons, data); err != nil {
		return err
	}
	if have == "" {
		fmt.Println(say("Imperial Raiders EPGP %s installed.", "Imperial Raiders EPGP %s instalado.", latest.version))
		fmt.Println(say("If WoW is open, close it and open it again.", "Si tienes WoW abierto, ciérralo y vuelve a abrirlo."))
	} else {
		fmt.Println(say("Imperial Raiders EPGP updated: %s -> %s", "Imperial Raiders EPGP actualizado: %s -> %s", have, latest.version))
		fmt.Println(say("If WoW is open, type /reload in the chat.", "Si tienes WoW abierto, escribe /reload en el chat."))
	}
	return nil
}

// askGame returns the _retail_ folder: the remembered one, the one Windows knows, or the one the player types.
func askGame(keys *bufio.Reader) (string, error) {
	remembered := filepath.Join(settingsFolder(), "wow.txt")
	saved, _ := os.ReadFile(remembered)
	for _, place := range append([]string{string(saved)}, gamePlaces()...) {
		if game := retail(place); game != "" {
			return game, nil
		}
	}
	for {
		fmt.Println(say("WoW was not found. Drag its folder here, or type its path, and press Enter:",
			"No encontré WoW. Arrastra aquí su carpeta, o escribe la ruta, y pulsa Enter:"))
		line, err := keys.ReadString('\n')
		if game := retail(line); game != "" {
			if os.MkdirAll(filepath.Dir(remembered), 0o755) == nil {
				os.WriteFile(remembered, []byte(game), 0o644)
			}
			return game, nil
		}
		if err != nil {
			return "", errNoGame
		}
	}
}

// retail turns the WoW folder, or any folder inside _retail_, into the _retail_ folder. Empty if it is not WoW.
func retail(place string) string {
	place = strings.Trim(strings.TrimSpace(place), `"'`)
	if place == "" {
		return ""
	}
	place = filepath.Clean(place)
	if !filepath.IsAbs(place) {
		return ""
	}
	if inside := filepath.Join(place, "_retail_"); isGame(inside) {
		return inside
	}
	for {
		if strings.EqualFold(filepath.Base(place), "_retail_") && isGame(place) {
			return place
		}
		up := filepath.Dir(place)
		if up == place {
			return ""
		}
		place = up
	}
}

func isGame(folder string) bool {
	for _, name := range []string{"Wow.exe", "Interface"} {
		if _, err := os.Stat(filepath.Join(folder, name)); err == nil {
			return true
		}
	}
	return false
}

var (
	errNoGame  = errors.New("no game folder")
	errNetwork = errors.New("network")
	errRelease = errors.New("no usable release")
	errDamaged = errors.New("damaged download")
	errLinked  = errors.New("addon folder is a link")
	errInUse   = errors.New("addon folder in use")
)

func explain(err error) string {
	var text string
	switch {
	case errors.Is(err, errNoGame):
		return say("No WoW folder was given. Nothing was changed.", "No se indicó la carpeta de WoW. No se cambió nada.")
	case errors.Is(err, errNetwork):
		text = say("GitHub did not answer. Check your connection and try again later.", "GitHub no respondió. Revisa tu conexión e inténtalo más tarde.")
	case errors.Is(err, errRelease):
		text = say("No version to download was found on GitHub.", "No encontré ninguna versión para descargar en GitHub.")
	case errors.Is(err, errDamaged):
		text = say("The download is damaged. Try again.", "La descarga llegó dañada. Inténtalo de nuevo.")
	case errors.Is(err, errLinked):
		text = say("The addon folder is a link, so it was left alone.", "La carpeta del addon es un enlace, así que no la toqué.")
	case errors.Is(err, errInUse), errors.Is(err, fs.ErrPermission):
		text = say("Windows did not allow the change. Close WoW and try again.", "Windows no permitió el cambio. Cierra WoW e inténtalo de nuevo.")
	default:
		text = say("Something went wrong.", "Algo salió mal.")
	}
	return text + "\n" + say("Your addon was not changed.", "Tu addon no cambió.") + "\n(" + err.Error() + ")"
}
