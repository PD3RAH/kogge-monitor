// KOGGE Monitor - meeluisteren met KOGGE Chat
// Copyright (c) 2026 Richard A. Hendriksen, PD3RAH
// Vrije software onder de MIT-licentie; zie het bestand LICENSE.

package main

import "testing"

type pttTeller struct{ aan int }

func (p *pttTeller) SetFreq(int64) error     { return nil }
func (p *pttTeller) GetFreq() (int64, error) { return 0, nil }
func (p *pttTeller) SetMode(bool) error      { return nil }
func (p *pttTeller) PTT(on bool) error {
	if on {
		p.aan++
	}
	return nil
}
func (p *pttTeller) Meters() (Meters, error)       { return Meters{}, nil }
func (p *pttTeller) MeterSet(bool) (Meters, error) { return Meters{}, nil }
func (p *pttTeller) Close() error                  { return nil }

// De monitor zendt nooit: geen Tune-opdracht, en de CAT-laag weigert PTT-aan,
// ook met CAT-PTT ingesteld (19-12-2026).
func TestMonitorZendtNooit(t *testing.T) {
	set := &pttTeller{}
	rc := &RigCtl{rig: set}
	rc.cfg.PTTMethod = "cat"
	if err := rc.PTT(true); err == nil {
		t.Fatal("PTT-aan werd niet geweigerd")
	}
	cfg := *defaultConfig()
	e := NewEngine(&cfg, NewHub())
	e.rig = rc
	handleCmd(e, "tune", 0, true, 0, 0, "", nil)
	if set.aan != 0 {
		t.Fatalf("de set kreeg %d keer PTT-aan", set.aan)
	}
}
