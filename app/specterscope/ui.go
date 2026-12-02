package main

// The right-click menu and the tray icon.
//
// Menu items never carry data of their own: each one runs a fixed call such as window.__menu('skin','cat') in the page,
// and the page checks the words again. The ticks in the menu follow whatever the page saved, so a change made with a
// keyboard shortcut shows up in the menu too.

import (
	"regexp"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
)

var plainWord = regexp.MustCompile(`^[a-z]{1,16}$`)

// plainID is for provider ids (lowercase letters, digits, dash, dot, underscore) in the subscription menu.
var plainID = regexp.MustCompile(`^[a-z0-9_.-]{1,24}$`)

type UI struct {
	app *application.App
	win *application.WebviewWindow
	cm  *application.ContextMenu

	skinItems   map[string]*application.MenuItem
	motionItems map[string]*application.MenuItem
	viewItems   map[string]*application.MenuItem
	colourMenu  *application.Menu
	colourFor   string
	quietItem   *application.MenuItem
	topItem     *application.MenuItem

	mu      sync.Mutex
	onTop   bool
	saveWin func()
	reset   func()

	// subscription menu: "auto" plus the provider ids the poller saw; subList is what the menu currently shows
	subMenu      *application.Menu
	subItems     map[string]*application.MenuItem
	subList      []string
	lastSub      string
	openGateways func()
}

func NewUI(app *application.App, win *application.WebviewWindow, onTop bool, saveWin func(), reset func()) *UI {
	u := &UI{app: app, win: win, onTop: onTop, saveWin: saveWin, reset: reset,
		skinItems: map[string]*application.MenuItem{}, motionItems: map[string]*application.MenuItem{}, viewItems: map[string]*application.MenuItem{}, subItems: map[string]*application.MenuItem{}}
	u.build()
	return u
}

// js runs one fixed call in the page. Both words are plain lowercase words from the catalog or from this file.
func (u *UI) js(cmd, arg string) {
	if !plainWord.MatchString(cmd) || !(plainWord.MatchString(arg) || plainID.MatchString(arg)) {
		return
	}
	u.win.ExecJS("window.__menu&&window.__menu('" + cmd + "','" + arg + "')")
}

func (u *UI) OnTop() bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.onTop
}

func (u *UI) SetOnTop(b bool) {
	u.mu.Lock()
	u.onTop = b
	u.mu.Unlock()
	u.win.SetAlwaysOnTop(b)
	u.topItem.SetChecked(b)
	u.cm.Update()
	u.saveWin()
}

func (u *UI) Quit() {
	u.saveWin()
	u.app.Quit()
}

func (u *UI) ToggleVisible() {
	if u.win.IsVisible() {
		u.win.Hide()
	} else {
		u.win.Show()
	}
}

func (u *UI) build() {
	u.cm = u.app.ContextMenu.New()

	// The keys and mouse actions, in the menu itself, since nothing else on screen names them.
	u.cm.Add("Click: next number   Drag: move").SetEnabled(false)
	u.cm.Add("Wheel: view   S skin   C colour   M motion   Q quiet").SetEnabled(false)
	u.cm.AddSeparator()

	view := u.cm.AddSubmenu("View   wheel or V")
	for _, v := range ViewCatalog {
		id := v.ID
		it := view.AddRadio(v.Name, id == DefaultView)
		it.OnClick(func(*application.Context) { u.js("view", id) })
		u.viewItems[id] = it
	}

	skin := u.cm.AddSubmenu("Skin   S")
	for _, s := range SkinCatalog {
		id := s.ID
		it := skin.AddRadio(s.Name, id == DefaultSkinID)
		it.OnClick(func(*application.Context) { u.js("skin", id) })
		u.skinItems[id] = it
	}
	u.colourMenu = u.cm.AddSubmenu("Colour   C")
	u.fillColours(DefaultSkinID, "")

	motion := u.cm.AddSubmenu("Motion   M")
	for _, m := range MotionCatalog {
		id := m.ID
		it := motion.AddRadio(m.Name, id == "calm")
		it.OnClick(func(*application.Context) { u.js("motion", id) })
		u.motionItems[id] = it
	}

	u.subMenu = u.cm.AddSubmenu("Subscription")
	u.fillSubs(nil)

	sim := u.cm.AddSubmenu("Simulate trouble")
	for _, e := range []struct{ label, kind string }{
		{"Slow request", "slow"}, {"Stalled request", "stall"}, {"API errors", "errors"}, {"Line lost", "lost"}, {"A minute of everything", "chaos"},
	} {
		kind := e.kind
		sim.Add(e.label).OnClick(func(*application.Context) { u.js("sim", kind) })
	}

	u.cm.AddSeparator()
	u.quietItem = u.cm.AddCheckbox("Quiet mode   Q", false)
	u.quietItem.OnClick(func(*application.Context) { u.js("quiet", "toggle") })
	u.topItem = u.cm.AddCheckbox("Always on top   Ctrl+T", u.onTop)
	u.topItem.OnClick(func(*application.Context) { u.SetOnTop(!u.OnTop()) })
	if AutostartSupported() {
		auto := u.cm.AddCheckbox("Start with Windows", AutostartEnabled())
		auto.OnClick(func(*application.Context) {
			_ = SetAutostart(!AutostartEnabled())
			auto.SetChecked(AutostartEnabled()) // show what is really set, even if the change failed
			u.cm.Update()
		})
	}
	u.cm.AddSeparator()
	u.cm.Add("Other gateways...").OnClick(func(*application.Context) {
		if u.openGateways != nil {
			u.openGateways()
		}
	})
	u.cm.Add("Reset position").OnClick(func(*application.Context) { u.reset() })
	u.cm.Add("Hide to tray").OnClick(func(*application.Context) { u.win.Hide() })
	u.cm.Add("Quit   Ctrl+Q").OnClick(func(*application.Context) { u.Quit() })
	u.app.ContextMenu.Add("main", u.cm)

	tray := u.app.SystemTray.New()
	if icon := trayIconPNG(); icon != nil {
		tray.SetIcon(icon)
	}
	tray.SetTooltip("Specter Scope")
	tm := u.app.Menu.New()
	tm.Add("Show / hide").OnClick(func(*application.Context) { u.ToggleVisible() })
	tm.Add("Quit").OnClick(func(*application.Context) { u.Quit() })
	tray.SetMenu(tm)
	tray.OnClick(func() { u.ToggleVisible() })
}

// fillColours lists the colour variants of the given skin and ticks the current one.
func (u *UI) fillColours(skinID, variantID string) {
	s, ok := findSkin(skinID)
	if !ok {
		return
	}
	if variantID == "" {
		variantID = s.Variants[0].ID
	}
	u.colourMenu.Clear()
	for _, v := range s.Variants {
		id := v.ID
		it := u.colourMenu.AddRadio(v.Name, id == variantID)
		it.OnClick(func(*application.Context) { u.js("colour", id) })
	}
	u.colourFor = skinID
}

// apply sets every tick from a saved choice. Not safe to call from another goroutine once the app runs: use Sync.
func (u *UI) apply(l Look) {
	skin := l.Skin
	if _, ok := findSkin(skin); !ok {
		skin = DefaultSkinID
	}
	motion := l.Motion
	if motion == "" {
		motion = "calm"
	}
	for id, it := range u.skinItems {
		it.SetChecked(id == skin)
	}
	u.fillColours(skin, l.Variants[skin])
	for id, it := range u.motionItems {
		it.SetChecked(id == motion)
	}
	for id, it := range u.viewItems {
		it.SetChecked(id == viewOf(l))
	}
	u.quietItem.SetChecked(l.Quiet)
	u.lastSub = l.Sub
	u.tickSubs()
	u.cm.Update()
}

// Sync is called when the page saved a new choice; it moves the ticks on the main thread.
func (u *UI) Sync(l Look) { application.InvokeSync(func() { u.apply(l) }) }

// fillSubs rebuilds the subscription submenu: "auto" first, then one radio per provider id.
// Only call it on the main thread (SetSubscriptions does that).
func (u *UI) fillSubs(list []string) {
	if u.subMenu == nil {
		return
	}
	u.subMenu.Clear()
	u.subItems = map[string]*application.MenuItem{}
	auto := u.subMenu.AddRadio("Auto (providers in use)", true)
	auto.OnClick(func(*application.Context) { u.js("sub", "auto") })
	u.subItems["auto"] = auto
	for _, id := range list {
		pid := id
		it := u.subMenu.AddRadio(pid, false)
		it.OnClick(func(*application.Context) { u.js("sub", pid) })
		u.subItems[pid] = it
	}
	u.tickSubs()
}

// tickSubs moves the subscription ticks to the saved choice (auto when nothing is chosen or it is not listed).
func (u *UI) tickSubs() {
	sel := u.lastSub
	if _, ok := u.subItems[sel]; !ok {
		sel = "auto"
	}
	for id, it := range u.subItems {
		it.SetChecked(id == sel)
	}
}

// SetSubscriptions is called from the poller's side when the set of providers changes. It is cheap when nothing changed.
func (u *UI) SetSubscriptions(all []string) {
	// only ids the page would accept (the menu sends them back to the page as words)
	list := []string{}
	for _, id := range all {
		if plainID.MatchString(id) && id != "auto" {
			list = append(list, id)
		}
	}
	application.InvokeSync(func() {
		if equalStrings(list, u.subList) {
			return
		}
		u.subList = append([]string(nil), list...)
		u.fillSubs(list)
		u.cm.Update()
	})
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// InitialSync is for before the app runs.
func (u *UI) InitialSync(l Look) { u.apply(l) }
