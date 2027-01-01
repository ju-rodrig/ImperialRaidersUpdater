//go:build !windows

package main

import "os"

// Only so that the tests run outside Windows.
func systemSpanish() bool    { return false }
func settingsFolder() string { return os.Getenv("UPDATER_SETTINGS") }
func window()                { console() }
func gamePlaces() []string   { return nil }
