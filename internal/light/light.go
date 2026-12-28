// Package light holds the hardware-independent lighting model.
package light

import (
	"fmt"
	"strconv"
	"strings"
)

type Color struct{ R, G, B uint8 }

func ParseColor(s string) (Color, error) {
	h := strings.TrimPrefix(s, "#")
	v, err := strconv.ParseUint(h, 16, 32)
	if err != nil || len(h) != 6 {
		return Color{}, fmt.Errorf("invalid colour %q, want #rrggbb", s)
	}
	return Color{uint8(v >> 16), uint8(v >> 8), uint8(v)}, nil
}

func (c Color) Hex() string { return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B) }

// Scale dims a colour to pct percent.
func (c Color) Scale(pct int) Color {
	f := func(v uint8) uint8 { return uint8(int(v) * pct / 100) }
	return Color{f(c.R), f(c.G), f(c.B)}
}

// Info describes a controllable keyboard.
type Info struct {
	ID     string   `json:"id"`
	Name   string   `json:"name"`
	Driver string   `json:"driver"`
	Zones  []string `json:"zones"`
	RGB    bool     `json:"rgb"`
	// Levels is the number of brightness steps above off when the hardware has
	// only a few (1 means on/off). 0 means brightness is effectively smooth.
	Levels int `json:"levels"`
	// DefaultLayout corrects hardware known to report itself wrongly.
	DefaultLayout string `json:"-"`
	// MaxFPS limits how often effects write to the hardware.
	MaxFPS int `json:"-"`
}

// Device is implemented by every hardware driver.
type Device interface {
	Info() Info
	// Apply sets one colour per zone and an overall brightness from 0 to 100.
	// Devices without RGB ignore the colours.
	Apply(colors []Color, brightness int) error
}

// Settings is what the user picked for a device.
type Settings struct {
	Effect     string   `json:"effect"` // static, breathing, cycle, wave, off
	Colors     []string `json:"colors"`
	Brightness int      `json:"brightness"` // 0-100
	Speed      int      `json:"speed"`      // 1-10
	// Layout overrides what the driver reports: "multi" (as reported),
	// "single" (one zone), "white" (no colour) or "auto". Empty keeps the
	// saved choice.
	Layout string `json:"layout,omitempty"`
}

func DefaultSettings() Settings {
	return Settings{Effect: "static", Colors: []string{"#ffffff"}, Brightness: 100, Speed: 5}
}
