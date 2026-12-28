package system

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"testing/fstest"
)

func TestAutostart(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if Autostart() {
		t.Fatal("enabled before being set")
	}
	if err := SetAutostart(true); err != nil {
		t.Fatal(err)
	}
	path, _ := autostartFile()
	entry, _ := os.ReadFile(path)
	if !Autostart() || !strings.Contains(string(entry), `" --hidden`) {
		t.Fatal(string(entry))
	}
	for range 2 { // disabling twice is fine
		if err := SetAutostart(false); err != nil || Autostart() {
			t.Fatal(err)
		}
	}
}

func TestNeed(t *testing.T) {
	root := t.TempDir()
	put := func(path, value string) {
		os.MkdirAll(filepath.Dir(root+path), 0o755)
		os.WriteFile(root+path, []byte(value), 0o644)
	}
	no := func() bool { return false }
	put("/sys/class/dmi/id/sys_vendor", "HP")
	put("/sys/class/dmi/id/product_name", "Victus 16")
	put("/sys/class/dmi/id/board_name", "8BD5")
	check := func(step string, want Action) {
		t.Helper()
		if got := need(root, false, true, func(string) bool { return false }, no); got != want {
			t.Errorf("%s: got %q, want %q", step, got, want)
		}
	}
	check("fresh machine", Driver)
	put("/sys/class/leds/hp::kbd_backlight/brightness", "0")
	check("driven by the kernel itself", None)
	put("/sys/module/hp_rgb_lighting/x", "")
	check("loaded but not set to load at boot", Driver)
	put("/etc/modules-load.d/hp-rgb-lighting.conf", "")
	check("complete", None)
	put("/sys/class/dmi/id/board_name", "8EDF")
	os.RemoveAll(root + "/sys/class/leds")
	os.RemoveAll(root + "/sys/module")
	check("excluded board", None)
}

// Runs the root setup script against stand-in commands.
func TestSetupScript(t *testing.T) {
	for _, c := range []struct {
		name, modprobe string
		exit           int
	}{{"loads", "exit 0", 0}, {"secure boot", "exit 1", 4}} {
		root, stubs := t.TempDir(), t.TempDir()
		stub := func(name, body string) {
			os.WriteFile(filepath.Join(stubs, name), []byte("#!/bin/sh\n"+body+"\n"), 0o755)
		}
		for _, cmd := range []string{"udevadm", "dkms", "gcc", "make"} {
			stub(cmd, "exit 0")
		}
		stub("modprobe", c.modprobe)
		stub("apt-get", `echo "unexpected apt-get" >&2; exit 9`)
		stub("mokutil", `case $1 in --sb-state) echo "SecureBoot enabled";; --test-key) echo "$2 is not enrolled";; --import) cat >/dev/null;; esac`)
		key := root + "/var/lib/shim-signed/mok/MOK.der"
		os.MkdirAll(filepath.Dir(key), 0o755)
		os.WriteFile(key, nil, 0o644)
		var release syscall.Utsname
		syscall.Uname(&release)
		var kernel []byte
		for _, ch := range release.Release {
			if ch == 0 {
				break
			}
			kernel = append(kernel, byte(ch))
		}
		os.MkdirAll(root+"/lib/modules/"+string(kernel)+"/build", 0o755)

		var input, stdout, stderr bytes.Buffer
		if err := archive(&input, fstest.MapFS{"dkms.conf": {Data: []byte("x")}}); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command("/bin/sh", "-c", setupScript, "kbdlight", "driver")
		cmd.Env = []string{"KBD_ROOT=" + root, "KBD_PATH=" + stubs + ":/usr/bin:/bin"}
		cmd.Stdin, cmd.Stdout, cmd.Stderr = &input, &stdout, &stderr
		cmd.Run()
		if got := cmd.ProcessState.ExitCode(); got != c.exit {
			t.Fatalf("%s: exit %d: %s", c.name, got, stderr.String())
		}
		for _, f := range []string{"/usr/src/hp-rgb-lighting-2.8.2/dkms.conf", "/etc/modules-load.d/hp-rgb-lighting.conf", "/etc/udev/rules.d/60-kbdlight.rules"} {
			if _, err := os.Stat(root + f); err != nil {
				t.Errorf("%s: %v", c.name, err)
			}
		}
		if c.exit == 4 && len(strings.TrimSpace(stdout.String())) != 8 {
			t.Errorf("password %q", stdout.String())
		}
	}
}

func TestCatalogue(t *testing.T) {
	yes := func(string) bool { return true }
	loaded := func(m string) bool { return m == "thinkpad_acpi" }
	if got := candidates("LENOVO\n", yes, loaded); len(got) != 1 || got[0] != "ideapad_laptop" {
		t.Error(got)
	}
	if got := candidates("Unknown Vendor", yes, loaded); got != nil {
		t.Error(got)
	}
}

func TestKernelDriverScript(t *testing.T) {
	for _, c := range []struct {
		name string
		led  bool
		exit int
	}{{"provides a backlight", true, 0}, {"provides nothing", false, 5}} {
		root, stubs := t.TempDir(), t.TempDir()
		body := "exit 0"
		if c.led {
			body = "mkdir -p " + root + "/sys/class/leds/x::kbd_backlight"
		}
		os.WriteFile(filepath.Join(stubs, "modprobe"), []byte("#!/bin/sh\n"+body+"\n"), 0o755)
		os.WriteFile(filepath.Join(stubs, "udevadm"), []byte("#!/bin/sh\n"), 0o755)
		cmd := exec.Command("/bin/sh", "-c", setupScript, "kbdlight", "kernel", "dell_laptop")
		cmd.Env = []string{"KBD_ROOT=" + root, "KBD_PATH=" + stubs + ":/usr/bin:/bin"}
		out, _ := cmd.CombinedOutput()
		if got := cmd.ProcessState.ExitCode(); got != c.exit {
			t.Fatalf("%s: exit %d: %s", c.name, got, out)
		}
		_, err := os.Stat(root + "/etc/modules-load.d/kbdlight-dell_laptop.conf")
		if (err == nil) != c.led {
			t.Errorf("%s: loads at boot = %v", c.name, err == nil)
		}
	}
}
