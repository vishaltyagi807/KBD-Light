package main

import (
	"embed"
	"flag"
	"io/fs"
	"log"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"kbdlight/internal/light"
	"kbdlight/internal/system"
)

//go:embed frontend
var assets embed.FS

//go:embed third_party/hp-rgb-lighting/hp-rgb-lighting.c third_party/hp-rgb-lighting/Makefile third_party/hp-rgb-lighting/dkms.conf
var hpDriver embed.FS

//go:embed packaging/linux/kbdlight.png
var icon []byte

func main() {
	hidden := flag.Bool("hidden", false, "start in the background")
	flag.Parse()

	ui, err := fs.Sub(assets, "frontend")
	if err != nil {
		log.Fatal(err)
	}
	if system.DriverSource, err = fs.Sub(hpDriver, "third_party/hp-rgb-lighting"); err != nil {
		log.Fatal(err)
	}
	ctl := light.NewController(light.DefaultPath())
	service := &LightingService{ctl: ctl, mu: &sync.Mutex{}}

	var window *application.WebviewWindow
	show := func() {
		window.Show()
		window.Focus()
	}
	app := application.New(application.Options{
		Name:        "KbdLight",
		Description: "Keyboard lighting controller",
		Icon:        icon,
		Services:    []application.Service{application.NewService(service)},
		Assets:      application.AssetOptions{Handler: application.BundledAssetFileServer(ui)},
		// Effects run in this process, so it must outlive its window.
		Linux:   application.LinuxOptions{DisableQuitOnLastWindowClosed: true, ProgramName: "kbdlight"},
		Windows: application.WindowsOptions{DisableQuitOnLastWindowClosed: true},
		// Opening KbdLight again brings back the running one.
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID:               "io.kbdlight.app",
			OnSecondInstanceLaunch: func(application.SecondInstanceData) { show() },
		},
		OnShutdown: func() {
			ctl.Shutdown()
			system.Shutdown()
		},
	})

	window = app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: "KbdLight", Width: 980, Height: 760, MinWidth: 720, MinHeight: 560,
		BackgroundColour: application.NewRGB(11, 12, 18),
		Hidden:           *hidden,
	})
	window.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		window.Hide()
		e.Cancel()
	})

	menu := app.NewMenu()
	menu.Add("Open KbdLight").OnClick(func(*application.Context) { show() })
	menu.AddSeparator()
	menu.Add("Quit").OnClick(func(*application.Context) { app.Quit() })
	tray := app.SystemTray.New()
	tray.SetIcon(icon)
	tray.SetTooltip("KbdLight")
	tray.SetMenu(menu)
	tray.OnClick(show)

	// Switched on the first time only, so that switching it off sticks.
	if !runningAsRoot() && firstTime("autostart-initialised") {
		if err := system.SetAutostart(true); err != nil {
			log.Print(err)
		}
	}
	// Connect without waiting for the window to be shown.
	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		go func() {
			service.autoSetup()
			service.watch(app.Context())
		}()
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
