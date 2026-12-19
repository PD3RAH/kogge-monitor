// KOGGE Monitor - meeluisteren met KOGGE Chat
// Copyright (c) 2026 Richard A. Hendriksen, PD3RAH
// Vrije software onder de MIT-licentie; zie het bestand LICENSE.

package main

import (
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// Opslaan van de statistiek tegelijk met binnenkomende bursts: geen race
// (go test -race).
func TestSWLStatistiekGelijktijdig(t *testing.T) {
	d := t.TempDir()
	l := &SWLLog{laatst: map[string]int64{}, stats: map[string]*StationStat{}, pad: filepath.Join(d, "log.jsonl"), statPad: filepath.Join(d, "stat.json")}
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 300; i++ {
			l.Gehoord(&SWLRegel{Call: "QA1ABC", T: time.Now().Unix(), Band: []string{"20m", "40m", "80m"}[i%3], Mode: "CHAT-W", SNR: -5})
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 300; i++ {
			l.mu.Lock()
			l.vuil = true
			l.mu.Unlock()
			l.bewaarStats()
		}
	}()
	wg.Wait()
}
