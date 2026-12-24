//go:build !windows && !darwin

package main

import "errors"

// Op Linux (onder andere de Linux-omgeving van een Chromebook) praat KOGGE
// Monitor niet rechtstreeks met de geluidskaart. Dat is geen gemis: de audio
// van een online SDR komt uit een tabblad van de browser, en die haalt de
// monitor met "SDR-tabblad delen" rechtstreeks binnen. Dat werkt beter dan
// via het geluidssysteem, want er gaat geen omzetting of volumeregeling
// tussen. Een opgenomen WAV openen kan ook gewoon.
func ListAudio() (ins, outs []string) { return nil, nil }

func newAudioIn() AudioIn   { return geenAudio{} }
func newAudioOut() AudioOut { return simOut{} }

type geenAudio struct{}

func (geenAudio) Start(dev string, cb func([]float64, int)) error {
	return errors.New("deze versie leest geen geluidsapparaten uit. " +
		"Gebruik \"SDR-tabblad delen\" voor de online SDR, of open een WAV-bestand")
}

func (geenAudio) Stop() {}
