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
	if len(os.Args) > 1 && os.Args[1] == "--console" {
		console()
		return
	}
	window()
}

// console does the same without a window: for tests and for anyone who prefers it.
func console() {
	keys := bufio.NewReader(os.Stdin)
	fmt.Print("Imperial Raiders Updater\n\n")
	code := 0
	if err := run(keys); err != nil {
		fmt.Println("\n" + reason(err) + "\n" + say("Your addon was not changed.", "Tu addon no cambió.") + "\n(" + err.Error() + ")")
		code = 1
	}
	os.Exit(code)
}

func run(keys *bufio.Reader) error {
	game, err := askGame(keys)
	if err != nil {
		return err
	}
	fmt.Println("WoW: " + game)
	done, err := update(game, func(view) {})
	if err != nil {
		return err
	}
	v := doneView(done)
	fmt.Println(v.head + ": " + v.version + "\n" + v.detail)
	return nil
}

type result struct {
	have, now string // versions before and after
	changed   bool
}

// update brings the addon of that _retail_ folder to the newest version.
func update(game string, tell func(view)) (result, error) {
	addons := filepath.Join(game, "Interface", "AddOns")
	have := installedVersion(filepath.Join(addons, addon))
	tell(searchingView())
	latest, err := latestRelease()
	if err != nil {
		return result{}, err
	}
	if have != "" && !newer(latest.version, have) {
		return result{have, have, false}, nil
	}
	data, err := download(latest, func(part float64) { tell(downloadingView(have, latest.version, part)) })
	if err != nil {
		return result{}, err
	}
	if err := install(addons, data); err != nil {
		return result{}, err
	}
	return result{have, latest.version, true}, nil
}

func rememberedFile() string { return filepath.Join(settingsFolder(), "wow.txt") }

func remember(game string) {
	if os.MkdirAll(filepath.Dir(rememberedFile()), 0o755) == nil {
		os.WriteFile(rememberedFile(), []byte(game), 0o644)
	}
}

// findGame returns the _retail_ folder: the remembered one, or the one Windows knows. Empty if there is none.
func findGame() string {
	saved, _ := os.ReadFile(rememberedFile())
	for _, place := range append([]string{string(saved)}, gamePlaces()...) {
		if game := retail(place); game != "" {
			return game
		}
	}
	return ""
}

// askGame is findGame, or the folder the player types.
func askGame(keys *bufio.Reader) (string, error) {
	if game := findGame(); game != "" {
		return game, nil
	}
	for {
		fmt.Println(say("WoW was not found. Type its folder and press Enter:", "No encontré WoW. Escribe su carpeta y pulsa Enter:"))
		line, err := keys.ReadString('\n')
		if game := retail(line); game != "" {
			remember(game)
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

// reason says what happened in plain words.
func reason(err error) string {
	switch {
	case errors.Is(err, errNoGame):
		return say("No WoW folder was given.", "No se indicó la carpeta de WoW.")
	case errors.Is(err, errNetwork):
		return say("GitHub did not answer. Check your connection.", "GitHub no respondió. Revisa tu conexión.")
	case errors.Is(err, errRelease):
		return say("There is no version to download on GitHub.", "No hay ninguna versión para descargar en GitHub.")
	case errors.Is(err, errDamaged):
		return say("The download is damaged.", "La descarga llegó dañada.")
	case errors.Is(err, errLinked):
		return say("The addon folder is a link, so it was left alone.", "La carpeta del addon es un enlace, así que no la toqué.")
	case errors.Is(err, errInUse), errors.Is(err, fs.ErrPermission):
		return say("Windows did not allow the change. Close WoW.", "Windows no permitió el cambio. Cierra WoW.")
	}
	return say("Something went wrong.", "Algo salió mal.")
}
