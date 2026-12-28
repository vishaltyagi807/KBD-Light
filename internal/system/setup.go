package system

// Action is something KbdLight can install or fix for this machine.
type Action string

const (
	None        Action = ""
	Driver      Action = "driver"      // build and load the bundled HP driver
	Kernel      Action = "kernel"      // load a driver that ships with Linux
	Permissions Action = "permissions" // let the user change keyboard colours
	OpenRGB     Action = "openrgb"     // install OpenRGB
)

// Describe says what an action does, for showing to the user.
func (a Action) Describe() string {
	switch a {
	case Kernel:
		return "Looking for a driver for your keyboard. Enter your password if asked."
	case Driver:
		return "Installing the keyboard driver. Enter your password if asked; this can take a few minutes."
	case Permissions:
		return "Allowing KbdLight to change keyboard colours. Enter your password if asked."
	case OpenRGB:
		return "Installing OpenRGB to look for your keyboard."
	}
	return ""
}
