package main

import (
	"testing"
	"time"
)

// Het venster bepaalt hoe lang de Monitor draait, niet het browserproces.
// Een browser die meteen afsluit (doorgegeven aan een draaiend exemplaar)
// mag de Monitor niet laten stoppen zolang er een pagina verbonden is.
func TestWachtOpVensterBlijftDraaienMetVenster(t *testing.T) {
	h := NewHub()
	h.mu.Lock()
	h.clients[make(chan []byte, 1)] = true
	h.last = time.Now()
	h.mu.Unlock()
	klaar := make(chan struct{})
	go func() {
		wachtOpVenster(h, time.Now(), 5*time.Millisecond, 50*time.Millisecond, 30*time.Millisecond)
		close(klaar)
	}()
	select {
	case <-klaar:
		t.Fatal("gestopt terwijl er nog een venster verbonden was")
	case <-time.After(200 * time.Millisecond):
	}
	h.mu.Lock()
	for c := range h.clients {
		delete(h.clients, c)
	}
	h.last = time.Now()
	h.mu.Unlock()
	select {
	case <-klaar:
	case <-time.After(time.Second):
		t.Fatal("niet gestopt nadat het venster weg was")
	}
}

// Verschijnt er nooit een venster, dan stopt de Monitor na de starttijd.
func TestWachtOpVensterStoptZonderVenster(t *testing.T) {
	h := &Hub{clients: map[chan []byte]bool{}} // nog nooit een venster gezien
	begin := time.Now()
	wachtOpVenster(h, begin, 5*time.Millisecond, 40*time.Millisecond, 30*time.Millisecond)
	if time.Since(begin) < 40*time.Millisecond {
		t.Fatal("te vroeg gestopt")
	}
}
