package driver

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/godbus/dbus/v5"

	"kbdlight/internal/light"
)

const ledRoot = "/sys/class/leds"

func platformDevices() ([]light.Device, []string) {
	devs := sysfsDevices(ledRoot)
	if len(devs) > 0 {
		return devs, nil
	}
	return nil, []string{diagnose(dmi("sys_vendor"), dmi("product_name"), "/sys/module", "/lib/modules/"+kernelRelease())}
}

func dmi(name string) string {
	b, _ := os.ReadFile("/sys/class/dmi/id/" + name)
	return strings.TrimSpace(string(b))
}

func kernelRelease() string {
	b, _ := os.ReadFile("/proc/sys/kernel/osrelease")
	return strings.TrimSpace(string(b))
}

// diagnose says what this particular system needs.
func diagnose(vendor, product, loaded, installed string) string {
	machine := fmt.Sprintf("No keyboard backlight found on this machine (%s %s).", vendor, product)
	lower := strings.ToLower(product)
	if vendor != "HP" || !(strings.Contains(lower, "victus") || strings.Contains(lower, "omen")) {
		return machine + " A newer kernel, a vendor kernel module or OpenRGB may add support."
	}
	if _, err := os.Stat(filepath.Join(loaded, "hp_rgb_lighting")); err == nil {
		return machine + " The HP driver is loaded but found no lighting; see: sudo dmesg | grep -i hp.rgb"
	}
	if found, _ := filepath.Glob(filepath.Join(installed, "updates/dkms/hp-rgb-lighting.ko*")); len(found) > 0 {
		return machine + " The HP driver is installed but not loaded. Run: sudo modprobe hp-rgb-lighting, then rescan."
	}
	return machine + " Install the KbdLight .deb package to set up the HP driver."
}

var (
	kbdLED     = regexp.MustCompile(`(?i)kbd.*backlight`)
	zoneSuffix = regexp.MustCompile(`[_-](\d+|left|center|right|wasd)$`)
)

// Named zones in left-to-right order; unnamed ones keep their numeric order.
var zoneRank = map[string]int{"left": 1, "wasd": 2, "center": 3, "right": 4}

func zoneName(led string) string {
	if m := zoneSuffix.FindStringSubmatch(led); m != nil {
		return m[1]
	}
	return ""
}

type sysfsLED struct {
	dir     string
	max     int
	channel []string // multi_index order; empty for single colour LEDs
}

type sysfsDevice struct {
	info light.Info
	leds []sysfsLED // one per zone
}

// sysfsDevices finds keyboard LEDs. LEDs that differ only by a numeric suffix
// are zones of one keyboard.
func sysfsDevices(root string) []light.Device {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil
	}
	var names []string
	for _, e := range entries {
		if kbdLED.MatchString(e.Name()) {
			names = append(names, e.Name())
		}
	}
	slices.SortFunc(names, func(a, b string) int {
		return cmp.Or(
			cmp.Compare(zoneSuffix.ReplaceAllString(a, ""), zoneSuffix.ReplaceAllString(b, "")),
			cmp.Compare(zoneRank[zoneName(a)], zoneRank[zoneName(b)]),
			cmp.Compare(a, b))
	})

	var out []light.Device
	byName := map[string]*sysfsDevice{}
	for _, name := range names {
		dir := filepath.Join(root, name)
		maxVal, err := readInt(filepath.Join(dir, "max_brightness"))
		if err != nil || maxVal <= 0 {
			continue
		}
		led := sysfsLED{dir: dir, max: maxVal}
		if b, err := os.ReadFile(filepath.Join(dir, "multi_index")); err == nil {
			led.channel = strings.Fields(string(b))
		}
		key := zoneSuffix.ReplaceAllString(name, "")
		d := byName[key]
		if d == nil {
			d = &sysfsDevice{info: light.Info{ID: "sysfs:" + key, Name: key, Driver: "Linux kernel", MaxFPS: 20}}
			if strings.HasPrefix(name, "hp:") {
				d.info.MaxFPS = 10 // every write is a firmware call
			}
			byName[key] = d
			out = append(out, d)
		}
		d.leds = append(d.leds, led)
		if len(led.channel) == 0 && led.max <= 10 {
			d.info.Levels = led.max
		}
		if strings.HasPrefix(name, "hp:") {
			d.info.DefaultLayout = hpLayout(dmi("board_name"))
		}
		zone := fmt.Sprintf("Zone %d", len(d.leds))
		switch n := zoneName(name); n {
		case "left", "center", "right":
			zone = strings.ToUpper(n[:1]) + n[1:]
		case "wasd":
			zone = "WASD"
		}
		d.info.Zones = append(d.info.Zones, zone)
		d.info.RGB = d.info.RGB || len(led.channel) > 0
	}
	return out
}

func (d *sysfsDevice) Info() light.Info { return d.info }

func (d *sysfsDevice) Apply(colors []light.Color, brightness int) error {
	for i, led := range d.leds {
		if len(led.channel) > 0 && i < len(colors) {
			values := make([]string, len(led.channel))
			for j, ch := range led.channel {
				var v uint8
				switch ch {
				case "red":
					v = colors[i].R
				case "green":
					v = colors[i].G
				case "blue":
					v = colors[i].B
				}
				values[j] = strconv.Itoa(int(v) * led.max / 255)
			}
			if err := write(filepath.Join(led.dir, "multi_intensity"), strings.Join(values, " ")); err != nil {
				return err
			}
		}
		// Round up so that a low non-zero brightness does not switch off a
		// keyboard with only a few hardware levels.
		level := (brightness*led.max + 99) / 100
		if err := setBrightness(led.dir, level); err != nil {
			return err
		}
	}
	return nil
}

func setBrightness(dir string, level int) error {
	err := write(filepath.Join(dir, "brightness"), strconv.Itoa(level))
	if !errors.Is(err, fs.ErrPermission) {
		return err
	}
	// logind lets the active desktop session set LED brightness without root.
	conn, dbusErr := dbus.SystemBus()
	if dbusErr != nil {
		return err
	}
	call := conn.Object("org.freedesktop.login1", "/org/freedesktop/login1/session/auto").
		Call("org.freedesktop.login1.Session.SetBrightness", 0, "leds", filepath.Base(dir), uint32(level))
	if call.Err != nil {
		return err
	}
	return nil
}

func write(path, value string) error {
	err := os.WriteFile(path, []byte(value), 0o644)
	if errors.Is(err, fs.ErrPermission) {
		return fmt.Errorf("%w (install packaging/linux/60-kbdlight.rules, see README)", err)
	}
	return err
}

func readInt(path string) (int, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(strings.TrimSpace(string(b)))
}
