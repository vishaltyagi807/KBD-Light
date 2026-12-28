package light

import (
	"fmt"
	"math"
	"time"
)

// Frame computes the zone colours and brightness of an effect at time t.
func Frame(s Settings, info Info, t time.Duration) ([]Color, int, error) {
	n := len(info.Zones)
	base := make([]Color, n)
	for i := range base {
		hex := "#ffffff"
		if len(s.Colors) > 0 {
			hex = s.Colors[min(i, len(s.Colors)-1)]
		}
		c, err := ParseColor(hex)
		if err != nil {
			return nil, 0, err
		}
		base[i] = c
	}
	brightness := max(0, min(100, s.Brightness))
	// Cycles per second: speed 1 is one cycle in 20 s, speed 10 one in 2 s.
	phase := t.Seconds() * float64(max(1, min(10, s.Speed))) / 20

	switch s.Effect {
	case "static":
	case "off":
		brightness = 0
	case "breathing":
		k := (1 - math.Cos(2*math.Pi*phase)) / 2
		if brightness > 0 {
			brightness = max(1, int(math.Round(float64(brightness)*k)))
		}
	case "cycle", "wave":
		if !info.RGB {
			return nil, 0, fmt.Errorf("effect %q needs an RGB keyboard", s.Effect)
		}
		for i := range base {
			offset := 0.0
			if s.Effect == "wave" {
				offset = float64(i) / float64(n)
			}
			base[i] = hue(phase + offset)
		}
	default:
		return nil, 0, fmt.Errorf("unknown effect %q", s.Effect)
	}
	return base, brightness, nil
}

// Animated reports whether an effect changes over time.
func Animated(effect string) bool {
	return effect == "breathing" || effect == "cycle" || effect == "wave"
}

// hue converts a position on the colour wheel (1.0 is a full turn) to RGB.
func hue(h float64) Color {
	h = (h - math.Floor(h)) * 6
	x := uint8(math.Round(255 * (1 - math.Abs(math.Mod(h, 2)-1))))
	switch int(h) {
	case 0:
		return Color{255, x, 0}
	case 1:
		return Color{x, 255, 0}
	case 2:
		return Color{0, 255, x}
	case 3:
		return Color{0, x, 255}
	case 4:
		return Color{x, 0, 255}
	}
	return Color{255, 0, x}
}
