//go:build !linux && !windows

package system

import (
	"errors"
	"io/fs"
)

var DriverSource fs.FS

func Needed(bool) Action           { return None }
func Setup(Action) (string, error) { return "", nil }
func findOpenRGB() string          { return "" }
func Autostart() bool              { return false }
func SetAutostart(bool) error      { return errors.New("not supported on this system") }
