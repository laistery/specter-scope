// Specter Scope: a tiny always-on-top window that shows how your AI gateway is doing.
// A transparent, frameless window hosting the page, fed by a read-only reader of the local Magpie.
package main

import (
	"context"
	"embed"
	"log"
	"os"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// The page is embedded into the executable; nothing is loaded from the network.
//
//go:embed all:frontend/dist
var assets embed.FS

func main() {
	prevForeground := foregroundWindow() // so the keyboard focus can go back to what you were typing in
	settings := LoadSettings(DefaultSettingsPath())

	// Read-only poller for the local Magpie. The page asks it for /api/state inside the window;
	// no network port is opened.
	poller := NewPoller(LoadConfig())
	// other gateways the user added (address and key in the settings window); their keys stay in the credential store
	gateways := NewGatewayStore(DefaultGatewaysPath(), osKeyStore{}, nil)
	poller.gateways = gateways.Get
	poller.keys = osKeyStore{}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	poller.Start(ctx)

	// Kiro's hooks append short event lines to a file; the program only reads it (no port is opened).
	kiro := NewKiroFeed(DefaultKiroFeedPath())
	kiro.Start(ctx)
	poller.Kiro = kiro

	var app *application.App
	app = application.New(application.Options{
		Name:        "Specter Scope",
		Description: "A tiny always-on-top monitor for your AI gateway",
		Assets: application.AssetOptions{
			Handler: poller.Handler(settings.Handler(gateways.Handler(application.AssetFileServerFS(assets)))),
		},
		// Starting it a second time just brings the first window forward.
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: "dev.gingerbread.specterscope",
			OnSecondInstanceLaunch: func(data application.SecondInstanceData) {
				if w, ok := app.Window.GetByName("main"); ok {
					w.Show()
					w.Focus()
				}
			},
		},
	})

	winStatePath := DefaultWinStatePath()
	onTop := true
	if s, ok := LoadWinState(winStatePath); ok && s.OnTop != nil {
		onTop = *s.OnTop
	}

	var ui *UI
	var mem *WindowMemory
	startView := viewOf(settings.Get())
	startSize := ViewDip(startView, nil)

	var win *application.WebviewWindow
	win = app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:      "main",
		Title:     "Specter Scope",
		Width:     int(startSize.W),
		Height:    int(startSize.H),
		MinWidth:  130,
		MinHeight: 100,
		Frameless: true,
		// It is created off screen and moved to where it was last time (or centred) as soon as it exists,
		// so it never flashes in the wrong place. (A hidden window is not created until it is shown, and Wails centres it then.)
		InitialPosition: application.WindowXY,
		X:               -20000,
		Y:               -20000,
		AlwaysOnTop:     onTop,
		// Fully see-through: only the character and his panel are drawn, nothing behind them.
		BackgroundType:   application.BackgroundTypeTransparent,
		BackgroundColour: application.NewRGBA(0, 0, 0, 0),
		Windows: application.WindowsWindow{
			// No Aero shadow or rounded-corner frame: on a transparent window they show up as a dark edge.
			DisableFramelessWindowDecorations: true,
		},
		URL: "/?live=1&transparent=1" + extraQuery(os.Getenv("SPECTER_QUERY")),
		// A frameless window has no close button, so give it two keys.
		KeyBindings: map[string]func(window application.Window){
			"ctrl+q": func(window application.Window) { ui.Quit() },
			"ctrl+t": func(window application.Window) { ui.SetOnTop(!ui.OnTop()) },
		},
	})

	native := func() uintptr { return uintptr(win.NativeWindow()) }
	save := func() {
		if mem != nil {
			mem.Save()
		}
	}
	ui = NewUI(app, win, onTop, save, func() {
		d := ViewPresets[viewOf(settings.Get())]
		resetWindowPlacement(native(), d.W, d.H)
		save()
	})
	ui.InitialSync(settings.Get())

	// the settings window for other gateways: created hidden, shown from the menu, and only hidden (never destroyed) on close
	gwWin := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:   "gateways",
		Title:  "Specter Scope: other gateways",
		URL:    "/gateways.html",
		Width:  480,
		Height: 560,
		Hidden: true,
	})
	gwWin.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		e.Cancel()
		gwWin.Hide()
	})
	ui.openGateways = func() {
		gwWin.Show()
		gwWin.Focus()
	}
	// When the page saves a different view (scroll wheel, menu, key V), the window takes that view's size.
	settings.OnChange = func(l Look) {
		ui.Sync(l)
		if mem != nil {
			mem.SetView(viewOf(l))
		}
	}

	// Wails posts its drag/resize presses without the mouse position, which makes the window leap.
	installDragFixWhenReady(native)

	mem = startWindowMemory(winStatePath, native, func() string { return viewOf(settings.Get()) },
		ui.OnTop, func(b bool) { ui.SetOnTop(b) })
	giveFocusBack(prevForeground, native, func() bool { return false })

	// the right-click menu's subscription list follows the providers the poller sees (cheap when unchanged)
	go func() {
		for range time.Tick(3 * time.Second) {
			ui.SetSubscriptions(poller.Subscriptions())
		}
	}()

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
