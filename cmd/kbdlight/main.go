// Command kbdlight controls keyboard lighting from a terminal.
package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"kbdlight/internal/driver"
	"kbdlight/internal/light"
)

func main() {
	def := light.DefaultSettings()
	list := flag.Bool("list", false, "list keyboards and exit")
	device := flag.String("device", "", "device ID (default: first found)")
	effect := flag.String("effect", def.Effect, "static, breathing, cycle, wave or off")
	colors := flag.String("color", "#ffffff", "comma-separated colours, one per zone")
	brightness := flag.Int("brightness", def.Brightness, "0-100")
	speed := flag.Int("speed", def.Speed, "1-10")
	layout := flag.String("layout", "", "auto, multi, single or white (default: keep saved choice)")
	identify := flag.Bool("identify", false, "light each zone differently and exit")
	flag.Parse()

	devices, notes := driver.Discover()
	ctl := light.NewController(light.DefaultPath())
	ctl.SetDevices(devices)
	states := ctl.States()

	if *list || len(states) == 0 {
		for _, s := range states {
			fmt.Printf("%s\t%s\t%s\teffects: %s\n", s.ID, s.Driver, s.Kind, strings.Join(s.Effects, ", "))
		}
		for _, n := range notes {
			fmt.Fprintln(os.Stderr, "note:", n)
		}
		if len(states) == 0 {
			fmt.Fprintln(os.Stderr, "no controllable keyboard found")
			os.Exit(1)
		}
		return
	}
	if *device == "" {
		*device = states[0].ID
	}
	if *identify {
		if err := ctl.Identify(*device); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		fmt.Println("Zones lit in different colours. Use -layout single if you see one colour, -layout white if only white.")
		return
	}
	err := ctl.Set(*device, light.Settings{Layout: *layout, Effect: *effect, Colors: strings.Split(*colors, ","), Brightness: *brightness, Speed: *speed})
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	if light.Animated(*effect) {
		fmt.Println("running effect, press Ctrl+C to stop")
		stop := make(chan os.Signal, 1)
		signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
		<-stop
		ctl.Shutdown()
	}
}
