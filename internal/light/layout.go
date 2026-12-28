package light

import (
	"fmt"
	"slices"
	"time"
)

// Shape returns the keyboard as it should be presented under a layout.
func Shape(hw Info, layout string) (Info, error) {
	if layout == "" || layout == "auto" {
		layout = hw.DefaultLayout
	}
	switch layout {
	case "", "multi":
	case "white":
		hw.RGB = false
		fallthrough
	case "single":
		hw.Zones = []string{"All keys"}
	default:
		return hw, fmt.Errorf("unknown layout %q", layout)
	}
	return hw, nil
}

// Kind names the type of lighting.
func Kind(i Info) string {
	switch {
	case !i.RGB && i.Levels == 1:
		return "On/off backlight"
	case !i.RGB:
		return "Single-colour backlight"
	case len(i.Zones) == 1:
		return "Single-zone RGB"
	case len(i.Zones) > 16:
		return "Per-key RGB"
	}
	return fmt.Sprintf("%d-zone RGB", len(i.Zones))
}

// Effects lists what a keyboard of this shape can show.
func Effects(i Info) []string {
	out := []string{"static"}
	if i.RGB || i.Levels == 0 || i.Levels >= 3 {
		out = append(out, "breathing")
	}
	if i.RGB {
		out = append(out, "cycle")
		if len(i.Zones) > 1 {
			out = append(out, "wave")
		}
	}
	return append(out, "off")
}

// Fit replaces an effect the keyboard cannot show. Unknown names are left for
// Frame to reject.
func Fit(s Settings, i Info) Settings {
	if !slices.Contains([]string{"breathing", "cycle", "wave"}, s.Effect) {
		return s
	}
	if s.Effect == "wave" && i.RGB && len(i.Zones) == 1 {
		s.Effect = "cycle"
	}
	if !slices.Contains(Effects(i), s.Effect) {
		s.Effect = "static"
	}
	return s
}

// expand maps the colours of a shaped keyboard onto the hardware zones.
func expand(colors []Color, shaped, hw Info) []Color {
	out := make([]Color, len(hw.Zones))
	for i := range out {
		switch {
		case !shaped.RGB:
			out[i] = Color{255, 255, 255}
		case len(colors) > 0:
			out[i] = colors[min(i, len(colors)-1)]
		}
	}
	return out
}

// render writes the frame of an effect at time t to the hardware.
func render(d Device, s Settings, t time.Duration) error {
	hw := d.Info()
	shaped, err := Shape(hw, s.Layout)
	if err != nil {
		return err
	}
	colors, brightness, err := Frame(s, shaped, t)
	if err != nil {
		return err
	}
	return d.Apply(expand(colors, shaped, hw), brightness)
}

// testColors are easy to tell apart.
var testColors = []Color{{255, 0, 0}, {0, 255, 0}, {0, 0, 255}, {255, 255, 0}, {255, 0, 255}, {0, 255, 255}}

// TestPattern gives every hardware zone its own colour.
func TestPattern(zones int) []Color {
	out := make([]Color, zones)
	for i := range out {
		out[i] = testColors[i%len(testColors)]
	}
	return out
}
