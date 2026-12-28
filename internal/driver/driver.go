// Package driver discovers keyboard lighting hardware.
package driver

import "kbdlight/internal/light"

// Discover returns every keyboard found, plus notes explaining anything that
// could not be used.
func Discover() (devices []light.Device, notes []string) {
	devices, notes = platformDevices()
	rgb, err := OpenRGB(openRGBAddr())
	// Only worth mentioning when nothing else found a keyboard.
	if err != nil && len(devices) == 0 {
		notes = append(notes, "OpenRGB: "+err.Error())
	}
	return append(devices, rgb...), notes
}
