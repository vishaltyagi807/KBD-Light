package system

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

const task = "KbdLight"

// DriverSource is unused: Windows needs no driver for the firmware interface.
var DriverSource fs.FS

// Needed offers OpenRGB when no keyboard was found and winget can install it.
func Needed(haveDevice bool) Action {
	if _, err := exec.LookPath("winget"); err != nil || haveDevice || findOpenRGB() != "" {
		return None
	}
	return OpenRGB
}

// Setup installs OpenRGB.
func Setup(a Action) (string, error) {
	if a != OpenRGB {
		return "", nil
	}
	cmd := exec.Command("winget", "install", "-e", "--id", "OpenRGB.OpenRGB", "--silent",
		"--accept-package-agreements", "--accept-source-agreements")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("installing OpenRGB failed: %v %s", err, strings.TrimSpace(string(out)))
	}
	return "", nil
}

func findOpenRGB() string {
	path := filepath.Join(os.Getenv("ProgramFiles"), "OpenRGB", "OpenRGB.exe")
	if _, err := os.Stat(path); err != nil {
		return ""
	}
	return path
}

func schtasks(args ...string) ([]byte, error) {
	cmd := exec.Command("schtasks", args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd.CombinedOutput()
}

// Autostart reports whether KbdLight starts at logon.
func Autostart() bool {
	_, err := schtasks("/query", "/tn", task)
	return err == nil
}

// SetAutostart uses a scheduled task, because Windows will not start a program
// that needs administrator rights from the Run key.
func SetAutostart(on bool) error {
	var out []byte
	var err error
	if !on {
		if !Autostart() {
			return nil
		}
		out, err = schtasks("/delete", "/tn", task, "/f")
	} else {
		var exe string
		if exe, err = os.Executable(); err != nil {
			return err
		}
		out, err = schtasks("/create", "/tn", task, "/sc", "onlogon", "/rl", "highest", "/tr", `"`+exe+`" --hidden`, "/f")
	}
	if err != nil {
		return fmt.Errorf("start at login: %s", strings.TrimSpace(string(out)))
	}
	return nil
}
