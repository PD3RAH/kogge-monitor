package main

import (
	"sync"
	"testing"
	"time"
)

// slotKijker is een geluidsbron die bij het stoppen controleert of het
// engine-slot op dat moment vrij is.
//
// Dat moet zo zijn. Stoppen wacht namelijk tot de opnamedraad klaar is, en
// die draad zit vrijwel altijd in de callback het engine-slot vast te pakken.
// Wordt Stop aangeroepen terwijl datzelfde slot al vastgehouden wordt, dan
// wachten ze op elkaar en staat het hele programma stil: ook het verversen
// van het scherm loopt over dat slot. Zo bevroor de monitor bij het opslaan
// van instellingen terwijl er audio binnenkwam.
type slotKijker struct {
	e       *Engine
	mu      sync.Mutex
	klem    bool
	gestopt bool
}

func (s *slotKijker) Start(dev string, cb func([]float64, int)) error { return nil }

func (s *slotKijker) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.gestopt = true
	if s.e.mu.TryLock() {
		s.e.mu.Unlock()
	} else {
		s.klem = true
	}
}

func TestAudioStoptBuitenHetEngineSlot(t *testing.T) {
	e := NewEngine(defaultConfig(), NewHub())
	k := &slotKijker{e: e}
	e.ain = k
	e.applyConfig()

	k.mu.Lock()
	defer k.mu.Unlock()
	if !k.gestopt {
		t.Fatal("de oude geluidsbron werd niet gestopt")
	}
	if k.klem {
		t.Fatal("de geluidsbron wordt gestopt terwijl het engine-slot vastzit: " +
			"de opnamedraad en applyConfig wachten dan op elkaar en het programma bevriest")
	}
}

// drukkeIn bootst een bron na die onophoudelijk samples aflevert, zoals
// WASAPI-loopback doet, en wacht bij het stoppen op zijn eigen draad.
type drukkeIn struct {
	mu   sync.Mutex
	stop chan struct{}
	done chan struct{}
}

func (d *drukkeIn) Start(dev string, cb func([]float64, int)) error {
	d.Stop()
	d.mu.Lock()
	d.stop, d.done = make(chan struct{}), make(chan struct{})
	stop, done := d.stop, d.done
	d.mu.Unlock()
	go func() {
		defer close(done)
		blok := make([]float64, 480)
		for {
			select {
			case <-stop:
				return
			default:
			}
			cb(blok, 48000)
		}
	}()
	return nil
}

func (d *drukkeIn) Stop() {
	d.mu.Lock()
	stop, done := d.stop, d.done
	d.stop, d.done = nil, nil
	d.mu.Unlock()
	if stop == nil {
		return
	}
	close(stop)
	<-done
}

// En dezelfde situatie nog eens in het echt: audio die binnenstroomt terwijl
// de instellingen een paar keer achter elkaar opnieuw toegepast worden.
func TestApplyConfigBevriestNietMetAudio(t *testing.T) {
	e := NewEngine(defaultConfig(), NewHub())
	klaar := make(chan struct{})
	go func() {
		defer close(klaar)
		for i := 0; i < 8; i++ {
			in := &drukkeIn{}
			e.mu.Lock()
			e.ain = in
			e.mu.Unlock()
			in.Start("", e.onDeviceAudio)
			time.Sleep(20 * time.Millisecond) // audio op gang laten komen
			e.applyConfig()
		}
	}()
	select {
	case <-klaar:
	case <-time.After(20 * time.Second):
		t.Fatal("applyConfig blijft hangen terwijl er audio binnenkomt")
	}
	e.ain.Stop()
}

// De opnamedraad mag NOOIT op het engine-slot komen te staan. Gebeurt dat
// wel, dan kan stoppen van de opname op die draad gaan wachten terwijl de
// stopper het slot vasthoudt - de bevriezing. Hier wordt het slot een paar
// seconden vastgehouden terwijl er audio binnenkomt; de bron moet gewoon
// door kunnen leveren en meteen kunnen stoppen.
func TestOpnamedraadWachtNooitOpHetEngineSlot(t *testing.T) {
	e := NewEngine(defaultConfig(), NewHub())
	go e.audioLus()

	in := &drukkeIn{}
	in.Start("", e.onDeviceAudio)

	e.mu.Lock() // engine bezig, bijvoorbeeld met een trage verwerking
	time.Sleep(2 * time.Second)

	gestopt := make(chan struct{})
	go func() { in.Stop(); close(gestopt) }()
	select {
	case <-gestopt:
	case <-time.After(5 * time.Second):
		e.mu.Unlock()
		t.Fatal("de opname kon niet stoppen terwijl het engine-slot vastzat")
	}
	e.mu.Unlock()
}
