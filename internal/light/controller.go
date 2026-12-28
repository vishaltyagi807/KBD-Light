package light

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"
)

// Controller owns the devices, runs effects and remembers settings.
type Controller struct {
	mu       sync.Mutex
	devices  []Device
	settings map[string]Settings
	stops    map[string]func()
	path     string // settings file; empty disables persistence
	lastErr  map[string]string
}

func NewController(path string) *Controller {
	c := &Controller{settings: map[string]Settings{}, stops: map[string]func(){}, lastErr: map[string]string{}, path: path}
	if b, err := os.ReadFile(path); err == nil {
		// A corrupt settings file just means starting from defaults.
		if json.Unmarshal(b, &c.settings) != nil || c.settings == nil {
			c.settings = map[string]Settings{}
		}
	}
	return c
}

// DefaultPath is the per-user settings file.
func DefaultPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "kbdlight", "settings.json")
}

// SetDevices replaces the device list, stopping all running effects.
func (c *Controller) SetDevices(devices []Device) {
	c.Close()
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, d := range c.devices {
		if closer, ok := d.(io.Closer); ok {
			closer.Close() // a failed close leaves nothing to do
		}
	}
	c.devices = devices
	c.lastErr = map[string]string{}
}

// State is a device together with its settings and last write error.
type State struct {
	Info
	Kind    string   `json:"kind"`
	Effects []string `json:"effects"`
	// HardwareZones is the zone count the driver reports, before any layout.
	HardwareZones int      `json:"hardwareZones"`
	Settings      Settings `json:"settings"`
	Error         string   `json:"error"`
}

func (c *Controller) States() []State {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := []State{}
	for _, d := range c.devices {
		info := d.Info()
		s, ok := c.settings[info.ID]
		if !ok {
			s = DefaultSettings()
		}
		shaped, err := Shape(info, s.Layout)
		if err != nil { // a hand-edited settings file
			shaped, s.Layout = info, ""
		}
		out = append(out, State{Info: shaped, Kind: Kind(shaped), Effects: Effects(shaped),
			HardwareZones: len(info.Zones), Settings: Fit(s, shaped), Error: c.lastErr[info.ID]})
	}
	return out
}

// Restore re-applies saved settings. Devices never configured are left alone.
func (c *Controller) Restore() {
	for _, st := range c.States() {
		c.mu.Lock()
		_, saved := c.settings[st.ID]
		c.mu.Unlock()
		if saved {
			if err := c.Set(st.ID, st.Settings); err != nil {
				c.setErr(st.ID, err)
			}
		}
	}
}

// LightUp switches on keyboards that have never been configured, so that a
// newly installed driver has a visible result.
func (c *Controller) LightUp() {
	for _, st := range c.States() {
		c.mu.Lock()
		_, saved := c.settings[st.ID]
		c.mu.Unlock()
		if !saved {
			if err := c.Set(st.ID, st.Settings); err != nil {
				c.setErr(st.ID, err)
			}
		}
	}
}

// Set applies settings to a device and saves them if the hardware accepts them.
func (c *Controller) Set(id string, s Settings) error {
	c.mu.Lock()
	i := slices.IndexFunc(c.devices, func(d Device) bool { return d.Info().ID == id })
	if i < 0 {
		c.mu.Unlock()
		return fmt.Errorf("no device %q", id)
	}
	dev := c.devices[i]
	if s.Layout == "" {
		s.Layout = c.settings[id].Layout
	}
	c.mu.Unlock()

	info := dev.Info()
	shaped, err := Shape(info, s.Layout)
	if err != nil {
		return err
	}
	s = Fit(s, shaped)
	if _, _, err := Frame(s, shaped, 0); err != nil {
		return err
	}
	c.stop(id)
	// Breathing starts dark, which is fine: the loop takes over immediately.
	if err := render(dev, s, 0); err != nil {
		c.setErr(id, err)
		return err
	}
	c.setErr(id, nil)
	if Animated(s.Effect) {
		c.start(dev, s)
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	c.settings[id] = s
	return c.save()
}

// Identify lights each hardware zone differently, so the user can say how many
// the keyboard really has. Saved settings are not changed.
func (c *Controller) Identify(id string) error {
	c.mu.Lock()
	i := slices.IndexFunc(c.devices, func(d Device) bool { return d.Info().ID == id })
	if i < 0 {
		c.mu.Unlock()
		return fmt.Errorf("no device %q", id)
	}
	dev := c.devices[i]
	c.mu.Unlock()
	c.stop(id)
	return dev.Apply(TestPattern(len(dev.Info().Zones)), 100)
}

func (c *Controller) start(dev Device, s Settings) {
	info := dev.Info()
	quit, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		tick := time.NewTicker(time.Second / time.Duration(max(1, info.MaxFPS)))
		defer tick.Stop()
		begin := time.Now()
		for {
			select {
			case <-quit:
				return
			case <-tick.C:
			}
			if err := render(dev, s, time.Since(begin)); err != nil {
				c.setErr(info.ID, err)
				return
			}
		}
	}()
	c.mu.Lock()
	defer c.mu.Unlock()
	c.stops[info.ID] = func() { close(quit); <-done }
}

func (c *Controller) stop(id string) {
	c.mu.Lock()
	stop := c.stops[id]
	delete(c.stops, id)
	c.mu.Unlock()
	if stop != nil {
		stop() // outside the lock: the effect loop may need it to finish
	}
}

// Close stops every effect.
func (c *Controller) Close() {
	c.mu.Lock()
	ids := make([]string, 0, len(c.stops))
	for id := range c.stops {
		ids = append(ids, id)
	}
	c.mu.Unlock()
	for _, id := range ids {
		c.stop(id)
	}
}

func (c *Controller) setErr(id string, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err == nil {
		delete(c.lastErr, id)
		return
	}
	c.lastErr[id] = err.Error()
}

// save must be called with c.mu held.
func (c *Controller) save() error {
	if c.path == "" {
		return nil
	}
	b, err := json.MarshalIndent(c.settings, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(c.path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(c.path, b, 0o644)
}

// Shutdown stops every effect and leaves those keyboards on a steady colour,
// rather than on whichever frame came last. Saved settings are unchanged.
func (c *Controller) Shutdown() {
	c.mu.Lock()
	var animated []Device
	for _, d := range c.devices {
		if _, running := c.stops[d.Info().ID]; running {
			animated = append(animated, d)
		}
	}
	c.mu.Unlock()
	c.Close()
	for _, d := range animated {
		c.mu.Lock()
		s := c.settings[d.Info().ID]
		c.mu.Unlock()
		s.Effect = "static"
		if err := render(d, s, 0); err != nil {
			c.setErr(d.Info().ID, err)
		}
	}
}
