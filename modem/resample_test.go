package modem

import (
	"math"
	"math/rand"
	"testing"
)

// Een toon moet na omzetten dezelfde frequentie houden, ook vanaf 44,1 kHz,
// en de blokgrenzen mogen geen sprongetjes geven.
func TestResamplerToon(t *testing.T) {
	for _, rate := range []int{44100, 48000, 22050, 8000, 96000} {
		r := NewResampler(rate)
		rng := rand.New(rand.NewSource(1))
		var out []float64
		const f0 = 1000.0
		i := 0
		for len(out) < 4*FS {
			// blokken van wisselende lengte, zoals een geluidskaart ze levert
			n := 200 + rng.Intn(800)
			blk := make([]float64, n)
			for k := range blk {
				blk[k] = math.Sin(2 * math.Pi * f0 * float64(i+k) / float64(rate))
			}
			i += n
			out = append(out, r.Process(blk)...)
		}
		out = out[FS/2:]

		// frequentie meten door nuldoorgangen te tellen
		cross := 0
		for k := 1; k < len(out); k++ {
			if out[k-1] < 0 && out[k] >= 0 {
				cross++
			}
		}
		got := float64(cross) * float64(FS) / float64(len(out))
		if math.Abs(got-f0) > 15 {
			t.Errorf("%d Hz: toon komt er op %.0f Hz uit, verwacht %.0f", rate, got, f0)
		}

		// sprongetjes: het verschil tussen opeenvolgende samples mag nooit
		// groter zijn dan wat een zuivere toon van 1000 Hz zelf maakt
		max := 2 * math.Pi * f0 / float64(FS) * 1.6
		for k := 1; k < len(out); k++ {
			if d := math.Abs(out[k] - out[k-1]); d > max {
				t.Fatalf("%d Hz: sprong van %.3f bij sample %d (hoogstens %.3f)", rate, d, k, max)
				break
			}
		}
	}
}

// De omzetter moet de juiste hoeveelheid samples leveren: 4 seconden in is
// 4 seconden uit, anders loopt de tijdbasis van de decoder weg.
func TestResamplerTempo(t *testing.T) {
	for _, rate := range []int{44100, 48000, 11025} {
		r := NewResampler(rate)
		n := 0
		for i := 0; i < 20; i++ {
			n += len(r.Process(make([]float64, rate/20)))
		}
		verwacht := FS
		if math.Abs(float64(n-verwacht)) > float64(FS)*0.01 {
			t.Errorf("%d Hz: %d samples uit één seconde, verwacht ongeveer %d", rate, n, verwacht)
		}
	}
}

// Ruis boven 6 kHz mag niet terugvouwen in de band.
func TestResamplerVouwtNiet(t *testing.T) {
	const rate = 44100
	r := NewResampler(rate)
	var out []float64
	for b := 0; b < 20; b++ {
		blk := make([]float64, rate/10)
		for k := range blk {
			i := b*len(blk) + k
			blk[k] = math.Sin(2 * math.Pi * 9000 * float64(i) / rate)
		}
		out = append(out, r.Process(blk)...)
	}
	out = out[FS:]
	var rms float64
	for _, v := range out {
		rms += v * v
	}
	rms = math.Sqrt(rms / float64(len(out)))
	if rms > 0.05 {
		t.Errorf("9 kHz komt met %.3f terug in de band", rms)
	}
}
