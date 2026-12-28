package system

import (
	"os/exec"
	"strings"
)

// kernelDrivers lists, by the start of the DMI system vendor, the drivers that
// ship with Linux and can provide a keyboard backlight. They are not always
// loaded automatically. Only these names are ever passed to the setup script.
var kernelDrivers = []struct {
	vendor  string
	modules []string
}{
	{"lenovo", []string{"thinkpad_acpi", "ideapad_laptop"}},
	{"dell", []string{"dell_laptop"}},
	{"asus", []string{"asus_nb_wmi"}},
	{"apple", []string{"applesmc"}},
	{"system76", []string{"system76_acpi"}},
	{"google", []string{"cros_kbd_led_backlight"}},
	{"framework", []string{"cros_kbd_led_backlight"}},
	{"samsung", []string{"samsung_galaxybook", "samsung_laptop"}},
	{"sony", []string{"sony_laptop"}},
	{"toshiba", []string{"toshiba_acpi"}},
	{"dynabook", []string{"toshiba_acpi"}},
	{"lg", []string{"lg_laptop"}},
	{"micro-star", []string{"msi_ec", "msi_wmi"}},
}

// candidates returns the drivers worth trying for a vendor: those this kernel
// has and has not loaded yet.
func candidates(vendor string, available, loaded func(string) bool) []string {
	vendor = strings.ToLower(vendor)
	var out []string
	for _, d := range kernelDrivers {
		if strings.HasPrefix(vendor, d.vendor) {
			for _, m := range d.modules {
				if !loaded(m) && available(m) {
					out = append(out, m)
				}
			}
		}
	}
	return out
}

func moduleAvailable(name string) bool {
	path, err := exec.LookPath("modinfo")
	if err != nil {
		path = "/usr/sbin/modinfo"
	}
	return exec.Command(path, "-n", name).Run() == nil
}
