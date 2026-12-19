package main

import (
	"fmt"
	"log"
	"runtime"
	"time"
)

// De wachthond kijkt of de engine nog beweegt.
//
// Bevriest het programma toch nog een keer, dan is gissen zinloos: dit schrijft
// op waar het vastzit. Elke seconde wordt geprobeerd het engine-slot even te
// pakken. Lukt dat een aantal seconden achtereen niet, dan staat er iets
// vast en gaat de volledige lijst met draden en hun positie in het logboek
// (kogge.log in de instellingenmap). Daarin is in één oogopslag te zien welke
// twee op elkaar wachten.
//
// De melding naar het scherm gaat buiten het engine-slot om, dus die komt
// er nog uit terwijl de rest vastzit.
const (
	wachtGrens   = 6 * time.Second // zo lang stil = er zit iets vast
	wachtHerhaal = 2 * time.Minute // niet vaker dan dit een nieuwe dump
)

func (e *Engine) wachthond() {
	var vastSinds time.Time
	var laatsteDump time.Time
	gemeld := false

	for {
		time.Sleep(time.Second)
		if e.mu.TryLock() {
			e.mu.Unlock()
			if gemeld {
				log.Printf("wachthond: engine reageert weer na %s",
					time.Since(vastSinds).Round(time.Second))
				e.setNotice("Het programma reageert weer.")
			}
			vastSinds, gemeld = time.Time{}, false
			continue
		}
		// slot bezet; dat mag heel even
		if vastSinds.IsZero() {
			vastSinds = time.Now()
			continue
		}
		if time.Since(vastSinds) < wachtGrens || time.Since(laatsteDump) < wachtHerhaal {
			continue
		}
		laatsteDump = time.Now()
		gemeld = true
		e.setNotice(fmt.Sprintf("Het programma zit vast (%s). "+
			"Er is een verslag weggeschreven in kogge.log; stuur dat op.",
			time.Since(vastSinds).Round(time.Second)))
		dumpDraden(time.Since(vastSinds))
	}
}

// dumpDraden schrijft alle draden met hun positie naar het logboek.
func dumpDraden(vast time.Duration) {
	buf := make([]byte, 1<<20)
	for {
		n := runtime.Stack(buf, true)
		if n < len(buf) {
			buf = buf[:n]
			break
		}
		if len(buf) >= 16<<20 {
			buf = buf[:n]
			break
		}
		buf = make([]byte, 2*len(buf))
	}
	log.Printf("==== VASTGELOPEN: engine-slot %s niet vrij ====\n%s\n==== einde verslag ====",
		vast.Round(time.Second), buf)
}
