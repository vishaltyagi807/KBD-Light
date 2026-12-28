package light

import (
	"slices"
	"testing"
)

func TestSingleZoneDefaultAndOverride(t *testing.T) {
	f := &fake{} // reports two RGB zones
	c := NewController("")
	c.SetDevices([]Device{f})
	s := Settings{Effect: "static", Colors: []string{"#ff0000", "#00ff00"}, Brightness: 100, Layout: "single"}
	if err := c.Set("fake", s); err != nil {
		t.Fatal(err)
	}
	if len(f.last) != 2 || f.last[1] != (Color{255, 0, 0}) {
		t.Fatal("single zone must write one colour everywhere", f.last)
	}
	// An empty layout keeps the saved one; wave degrades to cycle.
	s.Layout, s.Effect = "", "wave"
	if err := c.Set("fake", s); err != nil {
		t.Fatal(err)
	}
	c.Close()
	st := c.States()[0]
	if st.Kind != "Single-zone RGB" || st.Settings.Effect != "cycle" || st.HardwareZones != 2 {
		t.Fatalf("%+v", st)
	}
	s.Layout, s.Effect = "white", "cycle"
	if err := c.Set("fake", s); err != nil {
		t.Fatal(err)
	}
	if st := c.States()[0]; st.Settings.Effect != "static" || f.last[0] != (Color{255, 255, 255}) {
		t.Fatal(st.Settings, f.last)
	}
}

func TestShapeAndEffects(t *testing.T) {
	onOff := Info{Zones: []string{"a"}, Levels: 1}
	if Kind(onOff) != "On/off backlight" || !slices.Equal(Effects(onOff), []string{"static", "off"}) {
		t.Fatal(Kind(onOff), Effects(onOff))
	}
	quirk := Info{Zones: []string{"a", "b"}, RGB: true, DefaultLayout: "single"}
	for layout, zones := range map[string]int{"": 1, "auto": 1, "multi": 2} {
		if got, err := Shape(quirk, layout); err != nil || len(got.Zones) != zones {
			t.Error(layout, got.Zones, err)
		}
	}
}

func TestShutdownLeavesSteadyColour(t *testing.T) {
	f := &fake{}
	c := NewController("")
	c.SetDevices([]Device{f})
	if err := c.Set("fake", Settings{Effect: "breathing", Colors: []string{"#ff0000"}, Brightness: 80, Speed: 5}); err != nil {
		t.Fatal(err)
	}
	c.Shutdown()
	if f.level != 80 || f.last[0] != (Color{255, 0, 0}) || c.settings["fake"].Effect != "breathing" {
		t.Fatal(f.level, f.last, c.settings)
	}
}
