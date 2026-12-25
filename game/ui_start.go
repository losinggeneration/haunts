package game

import (
	"path/filepath"

	"github.com/MobRulesGames/haunts/base"
	"github.com/MobRulesGames/haunts/gin"
	"github.com/MobRulesGames/haunts/gui"
	"github.com/MobRulesGames/haunts/texture"
	"github.com/go-gl/gl/v2.1/gl"
)

type startLayout struct {
	Menu struct {
		X, Y    int
		Texture texture.Object
		Credits Button
		Story   Button
		Versus  Button
		Online  Button
		Options Button
		Quit    Button
	}
	Background texture.Object
}

type StartMenu struct {
	layout  startLayout
	region  gui.Region
	buttons []ButtonLike
	mx, my  int
	last_t  int64
}

func InsertStartMenu(ui gui.WidgetParent) error {
	var sm StartMenu
	datadir := base.GetDataDir()
	err := base.LoadAndProcessObject(filepath.Join(datadir, "ui", "start", "layout.json"), "json", &sm.layout)
	if err != nil {
		return err
	}
	sm.buttons = []ButtonLike{
		&sm.layout.Menu.Credits,
		&sm.layout.Menu.Story,
		&sm.layout.Menu.Versus,
		&sm.layout.Menu.Online,
		&sm.layout.Menu.Options,
		&sm.layout.Menu.Quit,
	}
	sm.layout.Menu.Credits.f = func(interface{}) {
		ui.RemoveChild(&sm)
		err := InsertCreditsMenu(ui)
		if err != nil {
			base.Error().Printf("Unable to make Credits Menu: %v", err)
			return
		}
	}
	sm.layout.Menu.Story.f = func(interface{}) {
		ui.RemoveChild(&sm)
		if err := InsertStoryMenu(ui); err != nil {
			base.Error().Printf("Unable to make Story Menu: %v", err)
		}
	}
	sm.layout.Menu.Versus.f = func(interface{}) {
		ui.RemoveChild(&sm)
		err := InsertMapChooser(
			ui,
			nil,
			func(name string) {
				ui.AddChild(MakeGamePanel(name, nil, nil, ""))
			},
			InsertStartMenu,
		)
		if err != nil {
			base.Error().Printf("Unable to make Map Chooser: %v", err)
			return
		}
	}
	sm.layout.Menu.Options.f = func(interface{}) {
		ui.RemoveChild(&sm)
		if err := InsertOptionsMenu(ui); err != nil {
			base.Error().Printf("Unable to make Options Menu: %v", err)
		}
	}
	sm.layout.Menu.Quit.f = func(interface{}) {
		if Quit != nil {
			Quit()
		}
	}
	sm.layout.Menu.Online.f = func(interface{}) {
		ui.RemoveChild(&sm)
		err := InsertOnlineMenu(ui)
		if err != nil {
			base.Error().Printf("Unable to make Online Menu: %v", err)
			return
		}
	}
	ui.AddChild(&sm)
	return nil
}

func (sm *StartMenu) Requested() gui.Dims {
	return gui.Dims{Dx: 1024, Dy: 768}
}

func (sm *StartMenu) Expandable() (bool, bool) {
	return false, false
}

func (sm *StartMenu) Rendered() gui.Region {
	return sm.region
}

func (sm *StartMenu) Think(g *gui.Gui, t int64) {
	if sm.last_t == 0 {
		sm.last_t = t
		return
	}
	dt := t - sm.last_t
	sm.last_t = t

	if sm.mx == 0 && sm.my == 0 {
		sm.mx, sm.my = gin.In().GetCursor("Mouse").Point()
	}
	for _, button := range sm.buttons {
		button.Think(sm.region.X, sm.region.Y, sm.mx, sm.my, dt)
	}
}

func (sm *StartMenu) Respond(g *gui.Gui, group gui.EventGroup) bool {
	cursor := group.Events[0].Key.Cursor()
	if cursor != nil {
		sm.mx, sm.my = cursor.Point()
	}

	if found, event := group.FindEvent(gin.MouseLButton); found && event.Type == gin.Press {
		hit := false
		for _, button := range sm.buttons {
			if button.handleClick(sm.mx, sm.my, nil) {
				hit = true
			}
		}
		if hit {
			return true
		}
	} else {
		hit := false
		for _, button := range sm.buttons {
			if button.Respond(group, nil) {
				hit = true
			}
		}
		if hit {
			return true
		}
	}
	return false
}

func (sm *StartMenu) Draw(region gui.Region) {
	sm.region = region
	gl.Color4ub(255, 255, 255, 255)
	sm.layout.Background.Data().RenderNatural(sm.region.X, sm.region.Y)
	sm.layout.Menu.Texture.Data().RenderNatural(sm.region.X+sm.layout.Menu.X, sm.region.Y+sm.layout.Menu.Y)
	for _, button := range sm.buttons {
		button.RenderAt(sm.region.X, sm.region.Y)
	}
}

func (sm *StartMenu) DrawFocused(region gui.Region) {
}

func (sm *StartMenu) String() string {
	return "start menu"
}
