package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

const defaultPort = 47327 // eigen poort, naast KOGGE Chat (47325)

// Versie van KOGGE Monitor.
const Versie = "1.0.0"

func main() {
	port := flag.Int("port", defaultPort, "HTTP-poort (localhost)")
	noWin := flag.Bool("nowindow", false, "geen venster openen")
	flag.Parse()

	lf, err := os.OpenFile(filepath.Join(appDir(), "kogge.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err == nil {
		log.SetOutput(lf)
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
	if *noWin {
		println("KOGGE Monitor draait op", url)
		select {}
	}
	waited := openWindow(url)
	if !waited {
		// browser-terugval: stop als er 20 s geen venster meer verbonden is
		for {
			time.Sleep(5 * time.Second)
			n, last := hub.Clients()
			if n == 0 && time.Since(last) > 20*time.Second {
				break
			}
		}
	}
	eng.Halt()
	eng.rig.Close()
}

func itoa(i int) string {
	return strconv.Itoa(i)
}
