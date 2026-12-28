package light

import (
	"path/filepath"
	"sync"
	"testing"
	"time"
)

type fake struct {
	mu     sync.Mutex
	writes int
	last   []Color
	level  int
}

func (f *fake) Info() Info {
	return Info{ID: "fake", Zones: []string{"a", "b"}, RGB: true, MaxFPS: 100}
}
func (f *fake) Apply(c []Color, b int) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.writes, f.last, f.level = f.writes+1, c, b
	return nil
}
func (f *fake) count() int { f.mu.Lock(); defer f.mu.Unlock(); return f.writes }

func TestParseColor(t *testing.T) {
	c, err := ParseColor("#0a80ff")
	if err != nil || c != (Color{10, 128, 255}) || c.Hex() != "#0a80ff" {
		t.Fatal(c, err)
	}
	for _, bad := range []string{"", "#fff", "#gggggg", "#1234567"} {
		if _, err := ParseColor(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

func TestControllerEffectsAndPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.json")
	f := &fake{}
	c := NewController(path)
	c.SetDevices([]Device{f})

	s := Settings{Effect: "wave", Brightness: 50, Speed: 10}
	if err := c.Set("fake", s); err != nil {
		t.Fatal(err)
	}
	time.Sleep(100 * time.Millisecond)
	c.Close()
	n := f.count()
	if n < 3 {
		t.Fatalf("effect wrote only %d frames", n)
	}
	time.Sleep(50 * time.Millisecond)
	if f.count() != n {
		t.Fatal("effect still running after Close")
	}

	s = Settings{Effect: "static", Colors: []string{"#ff0000"}, Brightness: 70, Speed: 1}
	if err := c.Set("fake", s); err != nil {
		t.Fatal(err)
	}
	if f.level != 70 || f.last[1] != (Color{255, 0, 0}) {
		t.Fatal(f.level, f.last)
	}
	if err := c.Set("fake", Settings{Effect: "disco"}); err == nil {
		t.Fatal("unknown effect accepted")
	}
	if got := NewController(path); got.settings["fake"].Brightness != 70 {
		t.Fatal("settings not saved", got.settings)
	}
}
