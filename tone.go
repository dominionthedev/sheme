package sheme

import (
	"math"

	"github.com/leraniode/wondertone/tone"
)

// withL returns a copy of t with its perceptual lightness replaced.
// Wondertone recomputes its perceptual representation for us and preserves
// the tone's vibrancy, hue, energy, name, mood, and alpha.
func withL(t tone.Tone, l float64) tone.Tone {
	return t.WithLight(clamp(l, 0, 100))
}

func withV(t tone.Tone, v float64) tone.Tone {
	return t.WithVibrancy(clamp(v, 0, 100))
}

func withH(t tone.Tone, h float64) tone.Tone {
	return t.WithHue(h)
}

func withLV(t tone.Tone, l, v float64) tone.Tone {
	return t.WithLight(clamp(l, 0, 100)).WithVibrancy(clamp(v, 0, 100))
}

func fromHLV(h, l, v float64) tone.Tone {
	return tone.New(
		tone.Light(clamp(l, 0, 100)),
		tone.Vibrancy(clamp(v, 0, 100)),
		tone.Hue(h),
	)
}

func clampTone(t tone.Tone, minL, maxL, minV, maxV float64) tone.Tone {
	return t.WithLight(clamp(t.Light(), minL, maxL)).WithVibrancy(clamp(t.Vibrancy(), minV, maxV))
}

// isZero reports whether t is firstTone's literal "nothing found" sentinel.
//
// Scope warning: this checks Name() == "" only. fromHLV never assigns a
// name, so every synthesized default tone in this package also has an
// empty name — isZero will report true for those too. It is only valid
// immediately after firstTone() returns, before any default is assigned.
// To check whether a field holds any real value later in the pipeline,
// compare against the zero value directly: t == tone.Tone{}.
func isZero(t tone.Tone) bool { return t.Name() == "" }

func deltaL(a, b tone.Tone) float64 { return math.Abs(a.Light() - b.Light()) }

func deltaH(a, b tone.Tone) float64 {
	d := math.Abs(a.Hue() - b.Hue())
	if d > 180 {
		d = 360 - d
	}
	return d
}

func clamp(v, min, max float64) float64 {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}
