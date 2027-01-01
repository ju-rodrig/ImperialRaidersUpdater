package main

func busyView(head, version string, progress float64) view {
	return view{head: head, version: version, color: white, busy: true, progress: progress}
}

func searchingView() view {
	return busyView(say("Looking for a new version", "Buscando una versión nueva"), "", 0)
}

func downloadingView(have, latest string, progress float64) view {
	return busyView(say("Downloading", "Descargando"), versions(have, latest), progress)
}

func versions(have, latest string) string {
	if have == "" || have == latest {
		return latest
	}
	return have + "  →  " + latest
}

var (
	closeButton  = func() button { return button{say("Close", "Cerrar"), doClose} }
	chooseButton = func() button { return button{say("Choose folder", "Elegir carpeta"), doChoose} }
)

func doneView(r result) view {
	v := view{color: good, version: versions(r.have, r.now), buttons: []button{closeButton()}}
	switch {
	case !r.changed:
		v.head = say("You are up to date", "Ya está al día")
		v.detail = say("You have the newest version.", "Tienes la versión más nueva.")
	case r.have == "":
		v.head = say("Installed", "Instalado")
		v.detail = say("If WoW is open, close it and open it again.", "Si tienes WoW abierto, ciérralo y vuelve a abrirlo.")
	default:
		v.head = say("Updated", "Actualizado")
		v.detail = say("With WoW open, type /reload in the chat.", "Con WoW abierto, escribe /reload en el chat.")
	}
	return v
}

func folderView(wrong bool) view {
	v := view{head: say("Where is WoW?", "¿Dónde está WoW?"), color: white, buttons: []button{chooseButton(), closeButton()},
		detail: say("It was not found on this PC. Choose the World of Warcraft folder.", "No lo encontré en esta PC. Elige la carpeta World of Warcraft.")}
	if wrong {
		v.head, v.color = say("That is not the WoW folder", "Esa no es la carpeta de WoW"), bad
		v.detail = say("Choose the folder named World of Warcraft.", "Elige la carpeta que se llama World of Warcraft.")
	}
	return v
}

func errorView(err error) view {
	return view{head: say("Could not update", "No se pudo actualizar"), color: bad, detail: reason(err) + " " + say("Your addon was not changed.", "Tu addon no cambió."),
		buttons: []button{{say("Try again", "Reintentar"), doRetry}, closeButton()}}
}
