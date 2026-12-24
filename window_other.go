//go:build !windows && !darwin

package main

import (
	"fmt"
	"os"
	"os/exec"
)

// openWindow opent de browser. In de Linux-omgeving van een Chromebook geeft
// xdg-open het adres door aan Chrome van ChromeOS zelf, en daar moet het ook
// heen: alleen die Chrome ziet het tabblad met de online SDR.
//
// Let op: in ChromeOS moet de poort doorgestuurd zijn (Instellingen >
// Ontwikkelaars > Linux > Poorten doorsturen). Alleen dan is het adres
// localhost, en alleen op localhost geeft Chrome een pagina toegang tot het
// delen van tabbladgeluid.
func openWindow(url string) bool {
	fmt.Println("KOGGE Monitor draait op", url)
	if _, err := exec.LookPath("xdg-open"); err == nil {
		if err := exec.Command("xdg-open", url).Start(); err == nil {
			return false // venster is geopend, maar wij wachten zelf af
		}
	}
	fmt.Println("Open dat adres in Chrome.")
	return false
}

func fatal(msg string) { fmt.Fprintln(os.Stderr, msg); os.Exit(1) }
