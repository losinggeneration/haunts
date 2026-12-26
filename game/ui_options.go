package game

import (
	"fmt"
	"path/filepath"

	"github.com/MobRulesGames/haunts/base"
	"github.com/MobRulesGames/haunts/gin"
	"github.com/MobRulesGames/haunts/gui"
	"github.com/MobRulesGames/haunts/texture"
	"github.com/go-gl/gl/v2.1/gl"
)

// Set by main, which owns the window.
var (
	// ApplyWindow makes the window match the settings.
	ApplyWindow func(base.Settings)

	// WindowSizes returns the window sizes to choose from.
	WindowSizes func() [][2]int

	// Quit ends the game.
	Quit func()
)

type optionsLayout struct {
	Background texture.Object
	Title      struct {
		X, Y   int
		String string
		Size   int
	}
	Fullscreen, Size, Backdrop, Back Button
}

// OptionsMenu lets the player change the settings.  Each option is a button
// that shows its setting and changes it when clicked.
type OptionsMenu struct {
	layout  optionsLayout
	region  gui.Region
	buttons []ButtonLike
	mx, my  int
	last_t  int64

	// The title art behind the menu, when it's shown from the start menu.
	art texture.Object
}

// MakeOptionsMenu makes the options menu, back runs when the player is done
// with it.
func MakeOptionsMenu(back func()) (*OptionsMenu, error) {
	var om OptionsMenu
	path := filepath.Join(base.GetDataDir(), "ui", "options", "layout.json")
	if err := base.LoadAndProcessObject(path, "json", &om.layout); err != nil {
		return nil, err
	}
	om.buttons = []ButtonLike{
		&om.layout.Fullscreen,
		&om.layout.Size,
		&om.layout.Backdrop,
		&om.layout.Back,
	}
	om.layout.Fullscreen.f = func(interface{}) {
		s := base.GetSettings()
		s.Fullscreen = !s.Fullscreen
		changeSettings(s)
	}
	om.layout.Size.f = func(interface{}) {
		s := base.GetSettings()
		var sizes [][2]int
		if WindowSizes != nil {
			sizes = WindowSizes()
		}
		next := nextSize(sizes, [2]int{s.Width, s.Height})
		s.Width, s.Height = next[0], next[1]
		changeSettings(s)
	}
	om.layout.Backdrop.f = func(interface{}) {
		s := base.GetSettings()
		s.Backdrop = !s.Backdrop
		changeSettings(s)
	}
	om.layout.Back.f = func(interface{}) { back() }
	om.showSettings()
	return &om, nil
}

// InsertOptionsMenu shows the options menu in place of the start menu.
func InsertOptionsMenu(ui gui.WidgetParent) error {
	var om *OptionsMenu
	om, err := MakeOptionsMenu(func() {
		ui.RemoveChild(om)
		if err := InsertStartMenu(ui); err != nil {
			base.Error().Printf("Unable to make Start Menu: %v", err)
		}
	})
	if err != nil {
		return err
	}
	om.art.Path = base.Path(filepath.Join(base.GetDataDir(), "ui", "start", "start.png"))
	ui.AddChild(om)
	return nil
}

func changeSettings(s base.Settings) {
	base.SetSettings(s)
	if ApplyWindow != nil {
		ApplyWindow(s)
	}
}

// nextSize returns the size after current in sizes, smallest first.  For a
// window that was dragged to some other size that's the first one wider than
// it.  After the last it goes back to the first.
func nextSize(sizes [][2]int, current [2]int) [2]int {
	if len(sizes) == 0 {
		return current
	}
	for i, s := range sizes {
		if s == current {
			return sizes[(i+1)%len(sizes)]
		}
	}
	for _, s := range sizes {
		if s[0] > current[0] {
			return s
		}
	}
	return sizes[0]
}

func onOff(on bool) string {
	if on {
		return "On"
	}
	return "Off"
}

// showSettings puts the current settings on the buttons.
func (om *OptionsMenu) showSettings() {
	s := base.GetSettings()
	om.layout.Fullscreen.Text.String = "Full Screen: " + onOff(s.Fullscreen)
	om.layout.Size.Text.String = fmt.Sprintf("Window Size: %d x %d", s.Width, s.Height)
	om.layout.Backdrop.Text.String = "Mansion Backdrop: " + onOff(s.Backdrop)
}

func (om *OptionsMenu) Requested() gui.Dims {
	return gui.Dims{Dx: 1024, Dy: 768}
}

func (om *OptionsMenu) Expandable() (bool, bool) {
	return false, false
}

func (om *OptionsMenu) Rendered() gui.Region {
	return om.region
}

func (om *OptionsMenu) Think(g *gui.Gui, t int64) {
	if om.last_t == 0 {
		om.last_t = t
		return
	}
	dt := t - om.last_t
	om.last_t = t
	if om.mx == 0 && om.my == 0 {
		om.mx, om.my = gin.In().GetCursor("Mouse").Point()
	}
	om.showSettings()
	for _, button := range om.buttons {
		button.Think(om.region.X, om.region.Y, om.mx, om.my, dt)
	}
}

func (om *OptionsMenu) Respond(g *gui.Gui, group gui.EventGroup) bool {
	cursor := group.Events[0].Key.Cursor()
	if cursor != nil {
		om.mx, om.my = cursor.Point()
	}
	if found, event := group.FindEvent(gin.Escape); found && event.Type == gin.Press {
		om.layout.Back.f(g)
		return true
	}
	if found, event := group.FindEvent(gin.MouseLButton); found && event.Type == gin.Press {
		for _, button := range om.buttons {
			if button.handleClick(om.mx, om.my, g) {
				return true
			}
		}
	}
	return false
}

func (om *OptionsMenu) Draw(region gui.Region) {
	om.region = region
	gl.Color4ub(255, 255, 255, 255)
	if om.art.Path != "" {
		om.art.Data().RenderNatural(region.X, region.Y)
	}
	bg := om.layout.Background.Data()
	x := region.X + region.Dx/2 - bg.Dx()/2
	y := region.Y + region.Dy/2 - bg.Dy()/2
	bg.RenderNatural(x, y)
	gl.Color4ub(255, 255, 255, 255)
	title := om.layout.Title
	d := base.GetDictionary(title.Size)
	d.RenderString(title.String, float64(x+title.X), float64(y+title.Y), 0, d.MaxHeight(), gui.Center)
	for _, button := range om.buttons {
		button.RenderAt(x, y)
	}
}

func (om *OptionsMenu) DrawFocused(region gui.Region) {
	om.Draw(region)
}

func (om *OptionsMenu) String() string {
	return "options menu"
}
