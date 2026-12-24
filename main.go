package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
	"time"
)

const defaultPort = 47327 // eigen poort, naast KOGGE Chat (47325)

// Versie van KOGGE Monitor.
const Versie = "1.1.0"

func main() {
	port := flag.Int("port", defaultPort, "HTTP-poort (localhost)")
	noWin := flag.Bool("nowindow", false, "geen venster openen")
	flag.Parse()

	lf, err := os.OpenFile(filepath.Join(appDir(), "kogge.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err == nil {
		log.SetOutput(lf)
		vangFoutenOp(lf) // een paniek komt zo in kogge.log in plaats van nergens
	}
	// draait KOGGE al? Dan alleen het venster openen.
	if r, err := http.Get("http://127.0.0.1:" + itoa(*port) + "/api/ping"); err == nil {
		r.Body.Close()
		if !*noWin {
			openWindow("http://127.0.0.1:" + itoa(*port) + "/")
		}
		return
	}
	cfg := loadConfig()
	hub := NewHub()
	eng := NewEngine(cfg, hub)
	url, err := startServer(eng, hub, *port)
	if err != nil {
		url, err = startServer(eng, hub, 0)
		if err != nil {
			fatal("Kan lokale server niet starten: " + err.Error())
		}
	}
	log.Println("KOGGE Monitor gestart op", url)
	eng.Start()
	// Ctrl+C of een stopsignaal: net zo netjes stoppen als bij het sluiten
	// van het venster, met de CAT-poort dicht (zoals KOGGE Chat 3.5.1).
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sig
		log.Println("stopsignaal ontvangen; KOGGE Monitor sluit af")
		eng.Halt()
		eng.rig.Close()
		os.Exit(0)
	}()
	if *noWin {
		println("KOGGE Monitor draait op", url)
		select {}
	}
	openWindow(url)
	// Hoe lang het programma draait, hangt af van het venster - niet van het
	// proces dat we net gestart hebben. Edge en Chrome geven een nieuw proces
	// meteen door aan een exemplaar dat al met hetzelfde profiel draait (of
	// aan de opstartboost) en sluiten zichzelf; wachten op dat proces
	// betekende dat de Monitor meteen afsloot terwijl het venster openstond,
	// en dat venster kreeg dan "127.0.0.1 refused to connect" te zien.
	//
	// Daarom kijken we naar het venster zelf: zolang er een pagina verbonden
	// is, draaien we door; we stoppen pas als er twintig seconden lang geen
	// meer hangt. Bij het starten krijgt het venster een minuut de tijd.
	wachtOpVenster(hub, time.Now(), 2*time.Second, 60*time.Second, 20*time.Second)
	eng.Halt()
	eng.rig.Close()
}

// wachtOpVenster keert terug zodra er geen venster meer verbonden is:
// nooit één verschenen binnen start, of het laatste is langer dan los weg.
func wachtOpVenster(hub *Hub, begonnen time.Time, stap, start, los time.Duration) {
	for {
		time.Sleep(stap)
		n, last := hub.Clients()
		if n > 0 {
			continue
		}
		if last.IsZero() {
			if time.Since(begonnen) > start {
				return
			}
			continue
		}
		if time.Since(last) > los {
			return
		}
	}
}

func itoa(i int) string {
	return strconv.Itoa(i)
}
