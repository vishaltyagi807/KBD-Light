// Package system starts the things KbdLight depends on and registers it to
// run at login.
package system

import (
	"net"
	"os"
	"os/exec"
	"sync"
	"time"
)

var (
	mu     sync.Mutex
	server *exec.Cmd
)

// StartOpenRGB launches an OpenRGB SDK server on this machine, if OpenRGB is
// installed and no server is listening. It returns a note if that failed.
func StartOpenRGB() string {
	mu.Lock()
	defer mu.Unlock()
	const addr = "127.0.0.1:6742"
	if server != nil || os.Getenv("OPENRGB_ADDR") != "" || listening(addr) {
		return ""
	}
	path := findOpenRGB()
	if path == "" {
		return ""
	}
	// Listen on loopback only: the SDK protocol has no authentication.
	cmd := exec.Command(path, "--server", "--server-host", "127.0.0.1")
	if err := cmd.Start(); err != nil {
		return "Could not start OpenRGB: " + err.Error()
	}
	exited := make(chan struct{})
	go func() { cmd.Wait(); close(exited) }()
	// Device detection takes a while before the port opens.
	for range 40 {
		if listening(addr) {
			server = cmd
			return ""
		}
		select {
		case <-exited:
			return "OpenRGB exited before its server started."
		case <-time.After(250 * time.Millisecond):
		}
	}
	server = cmd
	return "OpenRGB is still starting; press Rescan in a moment."
}

// Listening reports whether an OpenRGB server is running on this machine.
func Listening() bool { return listening("127.0.0.1:6742") }

// Shutdown stops the server if KbdLight started it.
func Shutdown() {
	mu.Lock()
	defer mu.Unlock()
	if server != nil {
		server.Process.Kill()
		server = nil
	}
}

func listening(addr string) bool {
	c, err := net.DialTimeout("tcp", addr, 200*time.Millisecond)
	if err != nil {
		return false
	}
	c.Close()
	return true
}
