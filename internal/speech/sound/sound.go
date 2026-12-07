package sound

import (
	"math"
)

const (
	TargetLUFS   = -18.0
	CeilingDBFS  = -1.0
	MaxGainDB    = 20.0
	absoluteGate = -70.0
	relativeGate = -10.0
	blockSeconds = 0.4
	stepSeconds  = 0.1
)

type biquad struct {
	b0, b1, b2, a1, a2 float64
}

func (f biquad) apply(in []float64) []float64 {
	out := make([]float64, len(in))

	var x1, x2, y1, y2 float64
	for i, x := range in {
		y := f.b0*x + f.b1*x1 + f.b2*x2 - f.a1*y1 - f.a2*y2
		x2, x1 = x1, x
		y2, y1 = y1, y
		out[i] = y
	}

	return out
}

func shelf(rate int) biquad {
	const gain, q, fc = 4.0, 1 / math.Sqrt2, 1500.0
	a := math.Pow(10, gain/40)
	w := 2 * math.Pi * fc / float64(rate)
	cos, alpha := math.Cos(w), math.Sin(w)/(2*q)
	sq := 2 * math.Sqrt(a) * alpha
	a0 := (a + 1) - (a-1)*cos + sq

	return biquad{
		b0: a * ((a + 1) + (a-1)*cos + sq) / a0,
		b1: -2 * a * ((a - 1) + (a+1)*cos) / a0,
		b2: a * ((a + 1) + (a-1)*cos - sq) / a0,
		a1: 2 * ((a - 1) - (a+1)*cos) / a0,
		a2: ((a + 1) - (a-1)*cos - sq) / a0,
	}
}

func highPass(rate int) biquad {
	const q, fc = 0.5, 38.0
	w := 2 * math.Pi * fc / float64(rate)
	cos, alpha := math.Cos(w), math.Sin(w)/(2*q)
	a0 := 1 + alpha

	return biquad{
		b0: (1 + cos) / 2 / a0,
		b1: -(1 + cos) / a0,
		b2: (1 + cos) / 2 / a0,
		a1: -2 * cos / a0,
		a2: (1 - alpha) / a0,
	}
}

func Loudness(samples []float32, rate int) float64 {
	if len(samples) == 0 || rate <= 0 {
		return math.Inf(-1)
	}

	in := make([]float64, len(samples))
	for i, s := range samples {
		in[i] = float64(s)
	}

	weighted := highPass(rate).apply(shelf(rate).apply(in))
	block := int(blockSeconds * float64(rate))
	step := int(stepSeconds * float64(rate))

	var powers []float64
	if len(weighted) <= block {
		powers = append(powers, meanSquare(weighted))
	} else {
		for start := 0; start+block <= len(weighted); start += step {
			powers = append(powers, meanSquare(weighted[start:start+block]))
		}
	}

	gated := gate(powers, absoluteGate)
	if len(gated) == 0 {
		return math.Inf(-1)
	}

	gated = gate(gated, lufs(mean(gated))+relativeGate)
	if len(gated) == 0 {
		return math.Inf(-1)
	}

	return lufs(mean(gated))
}

func Normalize(samples []float32, rate int) {
	loudness := Loudness(samples, rate)
	if math.IsInf(loudness, -1) {
		return
	}

	gain := math.Max(-MaxGainDB, math.Min(MaxGainDB, TargetLUFS-loudness))
	if peak := Peak(samples); peak > 0 {
		gain = math.Min(gain, CeilingDBFS-20*math.Log10(peak))
	}

	factor := float32(math.Pow(10, gain/20))
	for i := range samples {
		samples[i] *= factor
	}
}

func Peak(samples []float32) float64 {
	peak := 0.0
	for _, s := range samples {
		peak = math.Max(peak, math.Abs(float64(s)))
	}

	return peak
}

func Trim(samples []float32, rate int, thresholdDB, lead, tail float64) []float32 {
	peak := Peak(samples)
	if peak == 0 {
		return samples[:0]
	}

	threshold := float32(peak * math.Pow(10, thresholdDB/20))
	first, last := -1, -1

	for i, s := range samples {
		if s > threshold || s < -threshold {
			if first < 0 {
				first = i
			}

			last = i
		}
	}

	start := max(0, first-int(lead*float64(rate)))
	end := min(len(samples), last+1+int(tail*float64(rate)))

	return samples[start:end]
}

func Fade(samples []float32, rate int, seconds float64) {
	n := min(int(seconds*float64(rate)), len(samples)/2)
	for i := range n {
		g := float32(i) / float32(n)
		samples[i] *= g
		samples[len(samples)-1-i] *= g
	}
}

func meanSquare(x []float64) float64 {
	sum := 0.0
	for _, v := range x {
		sum += v * v
	}

	return sum / float64(len(x))
}

func mean(x []float64) float64 {
	sum := 0.0
	for _, v := range x {
		sum += v
	}

	return sum / float64(len(x))
}

func lufs(power float64) float64 {
	if power <= 0 {
		return math.Inf(-1)
	}

	return -0.691 + 10*math.Log10(power)
}

func gate(powers []float64, threshold float64) []float64 {
	var out []float64

	for _, p := range powers {
		if lufs(p) > threshold {
			out = append(out, p)
		}
	}

	return out
}
