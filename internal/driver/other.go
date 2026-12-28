//go:build !linux && !windows

package driver

import "kbdlight/internal/light"

func platformDevices() ([]light.Device, []string) { return nil, nil }
