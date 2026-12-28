package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"kbdlight/internal/driver"
	"kbdlight/internal/light"
	"kbdlight/internal/system"
)

// LightingService is the API exposed to the frontend.
type LightingService struct {
	ctl     *light.Controller
	mu      *sync.Mutex // the frontend calls concurrently
	notes   []string
	setup   string // progress or outcome of installing something
	pending system.Action
	busy    bool
	scanned bool
}

type Snapshot struct {
	Devices   []light.State `json:"devices"`
	Notes     []string      `json:"notes"`
	Autostart bool          `json:"autostart"`
	// CanSetup is true when something can still be installed.
	CanSetup bool `json:"canSetup"`
}

// scan finds the hardware and restores settings. s.mu must be held.
func (s *LightingService) scan() {
	s.ctl.SetDevices(nil)
	var notes []string
	devices, found := driver.Discover()
	// OpenRGB is only worth starting when nothing else drives a keyboard.
	if len(devices) == 0 {
		if note := system.StartOpenRGB(); note != "" {
			notes = append(notes, note)
		}
		devices, found = driver.Discover()
	}
	s.ctl.SetDevices(devices)
	s.ctl.Restore()
	s.notes, s.scanned = append(notes, found...), true
	s.pending = system.Needed(len(devices) > 0)
	if runningAsRoot() {
		s.notes = append(s.notes, "KbdLight is running as root (sudo). Start it normally, or your settings and start at login are not saved for you.")
	}
}

func (s *LightingService) snapshot() Snapshot {
	notes := s.notes
	if s.setup != "" {
		notes = append([]string{s.setup}, notes...)
	}
	return Snapshot{s.ctl.States(), notes, system.Autostart(), s.pending != system.None && !s.busy}
}

// Scan rediscovers hardware.
func (s *LightingService) Scan() Snapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.scan()
	return s.snapshot()
}

// State returns the current devices, scanning first if that has not happened.
func (s *LightingService) State() Snapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.scanned {
		s.scan()
	}
	return s.snapshot()
}

// Setup installs whatever this machine lacks, then connects to the keyboard.
// The lock is released while installing so the window stays usable.
func (s *LightingService) Setup() {
	s.mu.Lock()
	if !s.scanned {
		s.scan()
	}
	action := s.pending
	if action == system.None || s.busy {
		s.mu.Unlock()
		return
	}
	s.busy, s.setup = true, action.Describe()
	s.mu.Unlock()
	changed()

	note, err := system.Setup(action)
	if err != nil {
		note = err.Error()
	}
	s.mu.Lock()
	s.busy, s.setup = false, note
	s.scan()
	if err == nil {
		s.ctl.LightUp()
	}
	s.mu.Unlock()
	changed()
}

// autoSetup runs Setup, but asks only once per action so that cancelling is
// not followed by a password prompt at every login.
func (s *LightingService) autoSetup() {
	s.State()
	// One step can reveal the next, such as OpenRGB when no driver helped.
	for range 3 {
		s.mu.Lock()
		action := s.pending
		s.mu.Unlock()
		if action == system.None || !firstTime("setup-"+string(action)) {
			return
		}
		s.Setup()
	}
}

// watch reconnects when keyboards appear, disappear or stop responding.
func (s *LightingService) watch(ctx context.Context) {
	last := hardware()
	tick := time.NewTicker(5 * time.Second)
	defer tick.Stop()
	failures := 0
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		now := hardware()
		failing := slices.ContainsFunc(s.ctl.States(), func(d light.State) bool { return d.Error != "" })
		if !failing {
			failures = 0
		}
		// Give up after a few tries: some errors do not go away.
		if now != last || failing && failures < 3 {
			if failing {
				failures++
			}
			last = now
			s.Scan()
			changed()
		}
	}
}

// hardware summarises what could be connected, cheaply enough to poll.
func hardware() string {
	leds, _ := filepath.Glob("/sys/class/leds/*kbd*backlight*")
	return fmt.Sprint(leds, system.Listening())
}

// changed tells the window to reload.
func changed() {
	if app := application.Get(); app != nil {
		app.Event.Emit("devices-changed")
	}
}

func runningAsRoot() bool { return os.Geteuid() == 0 }

func (s *LightingService) Apply(id string, settings light.Settings) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.ctl.Set(id, settings)
}

// Identify shows the zone test pattern.
func (s *LightingService) Identify(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.ctl.Identify(id)
}

func (s *LightingService) SetAutostart(on bool) error { return system.SetAutostart(on) }

// Quit ends the program, which stops any running effect.
func (s *LightingService) Quit() { application.Get().Quit() }

// firstTime reports true once for each name, remembering across runs.
func firstTime(name string) bool {
	dir, err := os.UserConfigDir()
	if err != nil {
		return false
	}
	marker := filepath.Join(dir, "kbdlight", name)
	if _, err := os.Stat(marker); err == nil {
		return false
	}
	if os.MkdirAll(filepath.Dir(marker), 0o755) != nil {
		return false
	}
	return os.WriteFile(marker, nil, 0o644) == nil
}
