package main

import (
	"bytes"
	"log"
	"strings"
	"sync"
	"testing"
	"time"
)

// veiligeBuffer: de wachthond schrijft vanuit zijn eigen draad
type veiligeBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (v *veiligeBuffer) Write(p []byte) (int, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.b.Write(p)
}

func (v *veiligeBuffer) String() string {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.b.String()
}

// De wachthond moet een vastgelopen engine opmerken en opschrijven waar het
// misging. Hier wordt het slot expres vastgehouden.
func TestWachthondMerktVastlopenOp(t *testing.T) {
	var logboek veiligeBuffer
	oud := log.Writer()
	log.SetOutput(&logboek)
	defer log.SetOutput(oud)

	e := NewEngine(defaultConfig(), NewHub())
	go e.wachthond()

	e.mu.Lock()
	// de wachthond moet dit binnen wachtGrens + wat speling merken
	time.Sleep(wachtGrens + 3*time.Second)
	e.mu.Unlock()
	time.Sleep(2 * time.Second)

	tekst := logboek.String()
	if !strings.Contains(tekst, "VASTGELOPEN") {
		t.Fatal("de wachthond heeft het vastlopen niet gemeld")
	}
	if !strings.Contains(tekst, "TestWachthondMerktVastlopenOp") {
		t.Error("het verslag noemt niet welke draad het slot vasthield")
	}
	if !strings.Contains(tekst, "reageert weer") {
		t.Error("het herstel is niet gemeld")
	}
}
