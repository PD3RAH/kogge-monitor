package modem

import "math"

// Resampler zet een doorlopende audiostroom om van een willekeurige
// samplerate naar 12 kHz. Hij onthoudt zijn toestand tussen blokken, zodat er
// op de blokgrenzen geen sprongetjes ontstaan — een deler van een geheel
// getal volstaat niet, want geluidskaarten leveren vaak 44,1 kHz en dat is
// 3,675 keer 12 kHz.
type Resampler struct {
	step float64   // bronsamples per doelsample
	h    []float64 // laagdoorlaat op de bronsamplerate
	tail []float64 // filtergeschiedenis
	y    []float64 // gefilterde samples die nog niet verbruikt zijn
	pos  float64   // fractionele leespositie in y
}

// NewResampler maakt een omzetter van rate naar FS (12 kHz).
func NewResampler(rate int) *Resampler {
	const taps = 127
	fc := 0.45
	if rate > FS {
		fc = 0.45 * float64(FS) / float64(rate)
	}
	h := make([]float64, taps)
	sum := 0.0
	for i := range h {
		m := float64(i - taps/2)
		s := 2 * fc
		if m != 0 {
			s = math.Sin(2*math.Pi*fc*m) / (math.Pi * m)
		}
		w := 0.42 - 0.5*math.Cos(2*math.Pi*float64(i)/float64(taps-1)) +
			0.08*math.Cos(4*math.Pi*float64(i)/float64(taps-1))
		h[i] = s * w
		sum += h[i]
	}
	for i := range h {
		h[i] /= sum
	}
	return &Resampler{
		step: float64(rate) / float64(FS),
		h:    h,
		tail: make([]float64, taps-1),
	}
}

// Process zet één blok om. Het resultaat loopt naadloos door op het vorige.
func (r *Resampler) Process(x []float64) []float64 {
	if len(x) == 0 {
		return nil
	}
	n := len(r.h)
	buf := make([]float64, 0, len(r.tail)+len(x))
	buf = append(buf, r.tail...)
	buf = append(buf, x...)
	for i := 0; i+n <= len(buf); i++ {
		s := 0.0
		for k := 0; k < n; k++ {
			s += buf[i+k] * r.h[k]
		}
		r.y = append(r.y, s)
	}
	if len(buf) >= n-1 {
		r.tail = append(r.tail[:0], buf[len(buf)-(n-1):]...)
	}

	var out []float64
	for r.pos+1 < float64(len(r.y)) {
		j := int(r.pos)
		f := r.pos - float64(j)
		out = append(out, r.y[j]*(1-f)+r.y[j+1]*f)
		r.pos += r.step
	}
	// bij een stap groter dan 1 kan de leespositie voorbij het einde van dit
	// blok liggen; dan gaat de rest als voorsprong mee naar het volgende
	drop := int(r.pos)
	if drop > len(r.y) {
		drop = len(r.y)
	}
	if drop > 0 {
		r.y = append(r.y[:0], r.y[drop:]...)
		r.pos -= float64(drop)
	}
	return out
}
