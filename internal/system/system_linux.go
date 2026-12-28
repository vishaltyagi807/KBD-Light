package system

import (
	"archive/tar"
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"golang.org/x/sys/unix"
)

const module = "hp-rgb-lighting"

//go:embed setup.sh
var setupScript string

// DriverSource holds the files of the HP driver, set by the program that
// bundles them.
var DriverSource fs.FS

// Needed reports what this machine lacks. haveDevice says whether a keyboard
// was found.
func Needed(haveDevice bool) Action {
	if os.Geteuid() == 0 {
		return None
	}
	return need("", haveDevice, DriverSource != nil, moduleAvailable, openRGBPackaged)
}

// need inspects the system below root, which is empty outside tests.
func need(root string, haveDevice, haveSource bool, available func(string) bool, packaged func() bool) Action {
	read := func(path string) string {
		b, _ := os.ReadFile(root + path)
		return strings.TrimSpace(string(b))
	}
	exists := func(path string) bool {
		_, err := os.Stat(root + path)
		return err == nil
	}
	leds, _ := filepath.Glob(root + "/sys/class/leds/*kbd*backlight*")
	product := strings.ToLower(read("/sys/class/dmi/id/product_name"))
	hp := read("/sys/class/dmi/id/sys_vendor") == "HP" &&
		(strings.Contains(product, "victus") || strings.Contains(product, "omen")) &&
		// On 8EDF, asking the firmware about the keyboard cuts power to hardware.
		read("/sys/class/dmi/id/board_name") != "8EDF"

	if hp && haveSource {
		ours := exists("/sys/module/hp_rgb_lighting")
		// Install when nothing drives the keyboard, or when our driver does
		// but would be gone after a reboot.
		if len(leds) == 0 && !ours || ours && !exists("/etc/modules-load.d/"+module+".conf") {
			return Driver
		}
	}
	for _, led := range leds {
		path := led + "/multi_intensity"
		if _, err := os.Stat(path); err == nil && unix.Access(path, unix.W_OK) != nil {
			return Permissions
		}
	}
	if len(leds) == 0 && len(untried(root, available)) > 0 {
		return Kernel
	}
	if !haveDevice && !hp && findOpenRGB() == "" && packaged() {
		return OpenRGB
	}
	return None
}

// untried returns the catalogued drivers for this machine not yet loaded.
func untried(root string, available func(string) bool) []string {
	vendor, _ := os.ReadFile(root + "/sys/class/dmi/id/sys_vendor")
	return candidates(string(vendor), available, func(m string) bool {
		_, err := os.Stat(root + "/sys/module/" + m)
		return err == nil
	})
}

// openRGBPackaged reports whether this distribution's repositories may offer
// OpenRGB.
func openRGBPackaged() bool {
	if _, err := exec.LookPath("apt-cache"); err == nil {
		out, _ := exec.Command("apt-cache", "show", "openrgb").Output()
		return len(out) > 0
	}
	for _, manager := range []string{"dnf", "pacman", "zypper"} {
		if _, err := exec.LookPath(manager); err == nil {
			return true
		}
	}
	return false
}

// Setup carries out an action as root; the system asks for the password. The
// returned note is empty when nothing further is required.
func Setup(a Action) (note string, err error) {
	var input bytes.Buffer
	if a == Driver {
		if err := archive(&input, DriverSource); err != nil {
			return "", err
		}
	}
	args := []string{"/bin/sh", "-c", setupScript, "kbdlight", string(a)}
	if a == Kernel {
		args = append(args, untried("", moduleAvailable)...)
	}
	cmd := exec.Command("pkexec", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdin, cmd.Stdout, cmd.Stderr = &input, &stdout, &stderr
	err = cmd.Run()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		switch exit.ExitCode() {
		case 5:
			return "Tried the drivers Linux has for this laptop; none provides a keyboard backlight.", nil
		case 4:
			return fmt.Sprintf("One step left because Secure Boot is on. Write down this password: %s. "+
				"Restart, choose Enroll MOK, Continue, Yes, and type it. Then open KbdLight.",
				strings.TrimSpace(stdout.String())), nil
		case 126, 127:
			return "", errors.New("setup was cancelled: no permission given")
		}
	}
	if err != nil {
		lines := strings.Split(strings.TrimSpace(stderr.String()), "\n")
		return "", fmt.Errorf("setup failed: %v: %s", err, strings.Join(lines[max(0, len(lines)-3):], " / "))
	}
	return "", nil
}

// archive writes the regular files at the top of src as a tar stream.
func archive(w io.Writer, src fs.FS) error {
	entries, err := fs.ReadDir(src, ".")
	if err != nil {
		return err
	}
	out := tar.NewWriter(w)
	for _, e := range entries {
		data, err := fs.ReadFile(src, e.Name())
		if err != nil {
			return err
		}
		if err := out.WriteHeader(&tar.Header{Name: e.Name(), Mode: 0o644, Size: int64(len(data))}); err != nil {
			return err
		}
		if _, err := out.Write(data); err != nil {
			return err
		}
	}
	return out.Close()
}

func findOpenRGB() string {
	path, _ := exec.LookPath("openrgb")
	return path
}

func autostartFile() (string, error) {
	dir, err := os.UserConfigDir()
	return filepath.Join(dir, "autostart", "kbdlight.desktop"), err
}

// Autostart reports whether KbdLight starts at login.
func Autostart() bool {
	path, err := autostartFile()
	if err != nil {
		return false
	}
	_, err = os.Stat(path)
	return err == nil
}

// SetAutostart starts KbdLight hidden at login, or stops doing so.
func SetAutostart(on bool) error {
	path, err := autostartFile()
	if err != nil {
		return err
	}
	if !on {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	quoted := `"` + strings.NewReplacer(`\`, `\\\\`, `"`, `\\"`, "`", "\\\\`", `$`, `\\$`, `%`, `%%`).Replace(exe) + `"`
	entry := "[Desktop Entry]\nType=Application\nName=KbdLight\nIcon=kbdlight\nExec=" + quoted + " --hidden\nTerminal=false\n"
	return os.WriteFile(path, []byte(entry), 0o644)
}
