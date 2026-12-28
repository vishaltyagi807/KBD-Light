package driver

// HP boards whose keyboard has a single zone although the firmware interface
// accepts four colours. 8BD4 is listed by the hp-rgb-lighting driver; 8BD5 was
// reported by an owner.
var hpSingleZone = map[string]bool{"8BD4": true, "8BD5": true, "8D07": true, "8DCF": true}

func hpLayout(board string) string {
	if hpSingleZone[board] {
		return "single"
	}
	return ""
}
