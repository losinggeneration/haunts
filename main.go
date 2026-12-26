package main

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"runtime/pprof"

	"github.com/MobRulesGames/haunts/base"
	"github.com/MobRulesGames/haunts/game"
	"github.com/MobRulesGames/haunts/gin"
	"github.com/MobRulesGames/haunts/gui"
	"github.com/MobRulesGames/haunts/house"
	"github.com/MobRulesGames/haunts/mrgnet"
	"github.com/MobRulesGames/haunts/render"
	"github.com/MobRulesGames/haunts/sound"
	"github.com/Zyko0/go-sdl3/sdl"
	"github.com/go-gl/gl/v2.1/gl"

	// Need to pull in all of the actions we define here and not in
	// haunts/game because haunts/game/actions depends on it
	_ "github.com/MobRulesGames/haunts/game/actions"
	_ "github.com/MobRulesGames/haunts/game/ai"

	"github.com/MobRulesGames/haunts/game/status"
)

var (
	datadir                   string
	key_map                   base.KeyMap
	editors                   map[string]house.Editor
	editor                    house.Editor
	editor_name               string
	ui                        *gui.Gui
	anchor                    *gui.AnchorBox
	chooser                   *gui.FileChooser
	wdx, wdy                  int
	game_box                  *lowerLeftTable
	game_panel                *game.GamePanel
	zooming, dragging, hiding bool
)

func loadAllRegistries() {
	house.LoadAllFurnitureInDir(filepath.Join(datadir, "furniture"))
	house.LoadAllWallTexturesInDir(filepath.Join(datadir, "textures"))
	house.LoadAllRoomsInDir(filepath.Join(datadir, "rooms"))
	house.LoadAllDoorsInDir(filepath.Join(datadir, "doors"))
	house.LoadAllHousesInDir(filepath.Join(datadir, "houses"))
	game.LoadAllGearInDir(filepath.Join(datadir, "gear"))
	game.RegisterActions()
	status.RegisterAllConditions()
}

func init() {
	// SDL needs main to stay on the main thread.
	runtime.LockOSThread()
}

func setup() {
	rand.Seed(100)
	// TODO: This should not be OS-specific
	datadir = filepath.Join(os.Args[0], "..", "..")
	base.SetDatadir(datadir)
	base.Log().Printf("Setting datadir: %s", datadir)
	err := house.SetDatadir(datadir)
	if err != nil {
		panic(err.Error())
	}

	var key_binds base.KeyBinds
	base.LoadJson(filepath.Join(datadir, "key_binds.json"), &key_binds)
	key_map = key_binds.MakeKeyMap()
	base.SetDefaultKeyMap(key_map)

	wdx = 1024
	wdy = 750
	base.LoadSettings()
}

// drawUI draws the ui scaled into v.  Call it on the render thread.
func drawUI(v view) {
	gl.Viewport(int32(v.x), int32(v.y), int32(v.dx), int32(v.dy))
	ui.Draw()
}

type draggerZoomer interface {
	Drag(float64, float64)
	Zoom(float64)
}

// leftDragMin is how far the mouse has to move, in ui pixels, with the left
// button down before it drags the house rather than clicking.
const leftDragMin = 5

// How far the mouse has moved since a left drag might have started.
var leftMoved float64

// draggingAndZooming moves the view of the house.  The wheel always zooms
// with space held, and without it too when wheelZooms.  leftDrag says the
// left button is down somewhere it can drag the house.
func draggingAndZooming(dz draggerZoomer, wheelZooms, leftDrag bool) {
	if ui.FocusWidget() != nil {
		dragging = false
		zooming = false
		leftMoved = 0
		hideCursor(false)
		return
	}

	var zoom float64
	if wheelZooms || gin.In().GetKey(gin.Space).FramePressAmt() > 0 {
		zoom = gin.In().GetKey(gin.MouseWheelVertical).FramePressAmt()
	}
	dz.Zoom(zoom / 100)

	dz.Zoom(key_map["zoom in"].FramePressAmt() / 20)
	dz.Zoom(-key_map["zoom out"].FramePressAmt() / 20)

	// The sum, since a frame can have many motion events and FramePressAmt
	// only has the last.
	mx := gin.In().GetKey(gin.MouseXAxis).FramePressSum()
	my := gin.In().GetKey(gin.MouseYAxis).FramePressSum()
	if leftDrag {
		leftMoved += math.Abs(mx) + math.Abs(my)
	} else {
		leftMoved = 0
	}
	dragging = key_map["drag"].IsDown() || leftMoved >= leftDragMin
	if dragging && (mx != 0 || my != 0) {
		dz.Drag(-mx, my)
	}

	if (dragging || zooming) != hiding {
		hiding = (dragging || zooming)
		hideCursor(hiding)
	}
}

func gameMode() {
	if game_panel == nil {
		return
	}
	if game_panel.Active() {
		mx, my := gin.In().GetCursor("Mouse").Point()
		draggingAndZooming(game_panel.GetViewer(), game_panel.OverHouse(mx, my), game_panel.LeftDragging())
		if ui.FocusWidget() == nil && key_map["turn view"].FramePressCount() > 0 {
			game_panel.TurnView()
		}
	}
}

func editMode() {
	draggingAndZooming(editor.GetViewer(), false, false)
	if ui.FocusWidget() == nil && key_map["turn view"].FramePressCount() > 0 {
		editor.GetViewer().Turn()
	}
	if ui.FocusWidget() == nil {
		for name := range editors {
			if key_map[fmt.Sprintf("%s editor", name)].FramePressCount() > 0 && ui.FocusWidget() == nil {
				ui.RemoveChild(editor)
				editor_name = name
				editor = editors[editor_name]
				loadAllRegistries()
				editor.Reload()
				ui.AddChild(editor)
			}
		}

		if key_map["save"].FramePressCount() > 0 && chooser == nil {
			path, err := editor.Save()
			if err != nil {
				base.Warn().Printf("Failed to save: %v", err.Error())
			}
			if path != "" && err == nil {
				base.SetStoreVal(fmt.Sprintf("last %s path", editor_name), base.TryRelative(datadir, path))
			}
		}

		if key_map["load"].FramePressCount() > 0 && chooser == nil {
			callback := func(path string, err error) {
				ui.DropFocus()
				ui.RemoveChild(anchor)
				chooser = nil
				anchor = nil
				err = editor.Load(path)
				if err != nil {
					base.Warn().Printf("Failed to load: %v", err.Error())
				} else {
					base.SetStoreVal(fmt.Sprintf("last %s path", editor_name), base.TryRelative(datadir, path))
				}
			}
			chooser = gui.MakeFileChooser(filepath.Join(datadir, fmt.Sprintf("%ss", editor_name)), callback, gui.MakeFileFilter(fmt.Sprintf(".%s", editor_name)))
			anchor = gui.MakeAnchorBox(gui.Dims{Dx: wdx, Dy: wdy})
			anchor.AddChild(chooser, gui.Anchor{Wx: 0.5, Wy: 0.5, Bx: 0.5, By: 0.5})
			ui.AddChild(anchor)
			ui.TakeFocus(chooser)
		}

		// Don't select tabs in an editor if we're doing some other sort of command
		ok_to_select := true
		for _, v := range key_map {
			if v.FramePressCount() > 0 {
				ok_to_select = false
				break
			}
		}
		if ok_to_select {
			for i := 1; i <= 9; i++ {
				if gin.In().GetKey(gin.KeyId('0'+i)).FramePressCount() > 0 {
					editor.SelectTab(i - 1)
				}
			}
		}
	}
}

type lowerLeftTable struct {
	*gui.AnchorBox
}

func (llt *lowerLeftTable) AddChild(w gui.Widget) {
	llt.AnchorBox.AddChild(w, gui.Anchor{Wx: 0, Wy: 0, Bx: 0, By: 0})
}

// revision returns the git commit that the binary was built from.
func revision() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "unknown"
	}
	for _, s := range info.Settings {
		if s.Key == "vcs.revision" {
			return s.Value
		}
	}
	return "unknown"
}

func main() {
	defer func() {
		if r := recover(); r != nil {
			data := debug.Stack()
			base.Error().Printf("PANIC: %v\n", r)
			base.Error().Printf("PANIC: %s\n", string(data))
			base.CloseLog()
			fmt.Printf("PANIC: %s\n", string(data))
		}
	}()
	setup()
	base.Log().Printf("Version %s", revision())
	if host := os.Getenv("HAUNTS_SERVER"); host != "" {
		mrgnet.Host = host
	}
	if err := openWindow("Haunts", base.GetSettings()); err != nil {
		panic(err)
	}
	game.ApplyWindow = applySettings
	game.Quit = func() { quitWanted = true }
	game.WindowSizes = fittingSizes
	defer sdl.Quit()
	sound.Init()
	defer sound.Quit()
	render.Init()
	render.Queue(func() {
		if err := bindWindow(); err != nil {
			panic(err)
		}
		if err := gl.Init(); err != nil {
			panic(err)
		}
		gl.Enable(gl.BLEND)
		gl.BlendFunc(gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA)
	})
	base.InitShaders()
	runtime.GOMAXPROCS(8)
	var err error
	ui, err = gui.Make(gin.In(), gui.Dims{Dx: wdx, Dy: wdy}, filepath.Join(datadir, "fonts", "skia.ttf"))
	if err != nil {
		panic(err.Error())
	}
	loadAllRegistries()

	// TODO: Might want to be able to reload stuff, but this is sensitive because it
	// is loading textures.  We should probably redo the sprite system so that this
	// is easier to safely handle.
	game.LoadAllEntities()

	// Set up editors
	editors = map[string]house.Editor{
		"room":  house.MakeRoomEditorPanel(),
		"house": house.MakeHouseEditorPanel(),
	}
	for name, editor := range editors {
		path := base.GetStoreVal(fmt.Sprintf("last %s path", name))
		path = filepath.Join(datadir, path)
		if path != "" {
			editor.Load(path)
		}
	}
	editor_name = "room"
	editor = editors[editor_name]

	edit_mode := false
	game.Restart = func(menu func(gui.WidgetParent) error) {
		base.Log().Printf("Restarting...")
		ui.RemoveChild(game_box)
		game_box = &lowerLeftTable{gui.MakeAnchorBox(gui.Dims{Dx: 1024, Dy: 768})}
		err = menu(game_box)
		if err != nil {
			panic(err)
		}
		ui.AddChild(game_box)
		base.Log().Printf("Restarted")
	}
	game.Restart(game.InsertStartMenu)

	if base.IsDevel() {
		ui.AddChild(base.MakeConsole())
	}
	think()
	// Wait until now to create the dictionary because the render thread needs
	// to be running in advance.
	v := pixelView
	render.Queue(func() {
		drawUI(v)
	})
	render.Purge()

	var profile_output *os.File
	heap_prof_count := 0

	for !quitWanted && key_map["quit"].FramePressCount() == 0 {
		think()
		v := pixelView
		render.Queue(func() {
			sdl.GL_SwapWindow(window)
			drawUI(v)
		})
		render.Purge()

		for _, child := range game_box.GetChildren() {
			if gp, ok := child.(*game.GamePanel); ok {
				game_panel = gp
			}
		}

		if base.IsDevel() {
			if key_map["cpu profile"].FramePressCount() > 0 {
				if profile_output == nil {
					profile_output, err = os.Create(filepath.Join(datadir, "cpu.prof"))
					if err == nil {
						err = pprof.StartCPUProfile(profile_output)
						if err != nil {
							base.Log().Printf("Unable to start CPU profile: %v\n", err)
							profile_output.Close()
							profile_output = nil
						}
						base.Log().Printf("profout: %v\n", profile_output)
					} else {
						base.Log().Printf("Unable to start CPU profile: %v\n", err)
					}
				} else {
					pprof.StopCPUProfile()
					profile_output.Close()
					profile_output = nil
				}
			}

			if key_map["heap profile"].FramePressCount() > 0 {
				out, err := os.Create(filepath.Join(datadir, fmt.Sprintf("heap-%d.prof", heap_prof_count)))
				heap_prof_count++
				if err == nil {
					err = pprof.WriteHeapProfile(out)
					out.Close()
					if err != nil {
						base.Warn().Printf("Unable to write heap profile: %v", err)
					}
				} else {
					base.Warn().Printf("Unable to create heap profile: %v", err)
				}
			}

			if key_map["game mode"].FramePressCount()%2 == 1 {
				base.Log().Printf("Game mode change: %t", edit_mode)
				if edit_mode {
					ui.RemoveChild(editor)
					ui.AddChild(game_box)
				} else {
					ui.RemoveChild(game_box)
					ui.AddChild(editor)
				}
				edit_mode = !edit_mode

				if key_map["row up"].FramePressCount() > 0 {
					house.Num_rows += 25
				}
				if key_map["row down"].FramePressCount() > 0 {
					house.Num_rows -= 25
				}
				if key_map["steps up"].FramePressCount() > 0 {
					house.Num_steps++
				}
				if key_map["steps down"].FramePressCount() > 0 {
					house.Num_steps--
				}
				if key_map["noise up"].FramePressCount() > 0 {
					house.Noise_rate += 10
				}
				if key_map["noise down"].FramePressCount() > 0 {
					house.Noise_rate -= 10
				}
				if key_map["foo"].FramePressCount() > 0 {
					house.Foo = (house.Foo + 1) % 2
				}
			}

			if edit_mode {
				editMode()
			} else {
				gameMode()
			}
		}
		// Draw a cursor at the cursor - for testing an osx bug in glop.
		// zx, zy := gin.In().GetCursor("Mouse").Point()
		// render.Queue(func() {
		//   gl.Color4ub(255, 0, 0, 255)
		//   gl.Begin(gl.LINES)
		//   {
		//     gl.Vertex2i(int32(zx-25), int32(zy))
		//     gl.Vertex2i(int32(zx+25), int32(zy))
		//     gl.Vertex2i(int32(zx), int32(zy-25))
		//     gl.Vertex2i(int32(zx), int32(zy+25))
		//   }
		//   gl.End()
		// })
	}
}
