package main

import (
	"os"
	"path/filepath"
	"syscall"
	"unsafe"
)

func systemSpanish() bool {
	language, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetUserDefaultUILanguage").Call()
	return language&0x3ff == 0x0a
}

func settingsFolder() string {
	folder, err := os.UserConfigDir()
	if err != nil {
		folder = os.TempDir()
	}
	return filepath.Join(folder, "ImperialRaidersUpdater")
}

// gamePlaces lists where WoW may be: what its installer wrote in the registry, then the usual folders on each drive.
func gamePlaces() []string {
	places := []string{
		registryText(`SOFTWARE\Blizzard Entertainment\World of Warcraft`, "InstallPath"),
		registryText(`SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\World of Warcraft`, "InstallLocation"),
	}
	for drive := 'C'; drive <= 'Z'; drive++ {
		for _, folder := range []string{`Program Files (x86)\`, `Program Files\`, ``, `Games\`, `Juegos\`, `Battle.net\`, `Blizzard\`} {
			places = append(places, string(drive)+`:\`+folder+`World of Warcraft`)
		}
	}
	return places
}

// The WoW installer is a 32-bit program, so its keys are in the 32-bit side of the registry.
func registryText(path, name string) string {
	var key syscall.Handle
	p, _ := syscall.UTF16PtrFromString(path)
	n, _ := syscall.UTF16PtrFromString(name)
	if syscall.RegOpenKeyEx(syscall.HKEY_LOCAL_MACHINE, p, 0, syscall.KEY_READ|syscall.KEY_WOW64_32KEY, &key) != nil {
		return ""
	}
	defer syscall.RegCloseKey(key)
	var text [1024]uint16
	var kind uint32
	size := uint32(len(text) * 2)
	if syscall.RegQueryValueEx(key, n, nil, &kind, (*byte)(unsafe.Pointer(&text[0])), &size) != nil || kind != syscall.REG_SZ {
		return ""
	}
	return syscall.UTF16ToString(text[:size/2])
}
