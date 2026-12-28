package driver

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"kbdlight/internal/light"
)

func TestSysfs(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"hp::kbd_backlight", "hp::kbd_backlight_1", "input2::capslock"} {
		dir := filepath.Join(root, name)
		os.Mkdir(dir, 0o755)
		os.WriteFile(filepath.Join(dir, "max_brightness"), []byte("255\n"), 0o644)
		os.WriteFile(filepath.Join(dir, "multi_index"), []byte("blue red green\n"), 0o644)
	}
	devs := sysfsDevices(root)
	if len(devs) != 1 || len(devs[0].Info().Zones) != 2 {
		t.Fatalf("got %d devices", len(devs))
	}
	if err := devs[0].Apply([]light.Color{{R: 1, G: 2, B: 3}, {R: 4, G: 5, B: 6}}, 100); err != nil {
		t.Fatal(err)
	}
	for file, want := range map[string]string{
		"hp::kbd_backlight/multi_intensity":   "3 1 2",
		"hp::kbd_backlight_1/multi_intensity": "6 4 5",
		"hp::kbd_backlight_1/brightness":      "255",
	} {
		got, _ := os.ReadFile(filepath.Join(root, file))
		if string(got) != want {
			t.Errorf("%s = %q, want %q", file, got, want)
		}
	}
}

func TestSysfsNamedZones(t *testing.T) {
	root := t.TempDir()
	for _, zone := range []string{"center", "left", "right", "wasd"} {
		dir := filepath.Join(root, "hp::kbd_zoned_backlight-"+zone)
		os.Mkdir(dir, 0o755)
		os.WriteFile(filepath.Join(dir, "max_brightness"), []byte("255\n"), 0o644)
		os.WriteFile(filepath.Join(dir, "multi_index"), []byte("red green blue\n"), 0o644)
	}
	devs := sysfsDevices(root)
	if len(devs) != 1 {
		t.Fatalf("got %d devices", len(devs))
	}
	if got := strings.Join(devs[0].Info().Zones, " "); got != "Left WASD Center Right" {
		t.Fatal(got)
	}
}

func TestDiagnose(t *testing.T) {
	loaded, installed := t.TempDir(), t.TempDir()
	check := func(want string) {
		t.Helper()
		if got := diagnose("HP", "Victus 16", loaded, installed); !strings.Contains(got, want) {
			t.Error(got)
		}
	}
	check("Install the KbdLight")
	os.MkdirAll(filepath.Join(installed, "updates/dkms"), 0o755)
	os.WriteFile(filepath.Join(installed, "updates/dkms/hp-rgb-lighting.ko.zst"), nil, 0o644)
	check("sudo modprobe")
	os.Mkdir(filepath.Join(loaded, "hp_rgb_lighting"), 0o755)
	check("found no lighting")
}
