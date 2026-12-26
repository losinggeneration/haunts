package main

import (
	"fmt"

	"github.com/MobRulesGames/haunts/base"
	"github.com/MobRulesGames/haunts/gin"
	"github.com/Zyko0/go-sdl3/sdl"
)

// SDL wants the window, the events and the mouse handled on the main thread,
// while everything that touches OpenGL runs on the render thread.
var (
	window     *sdl.Window
	glContext  sdl.GLContext
	quitWanted bool // set once the user closes the window

	// Where the ui goes in the window, in pixels for drawing and in the
	// window's own units for the mouse.  They differ on high dpi screens.
	pixelView, mouseView view
)

// view is the part of the window that the ui is drawn in.  The ui is laid
// out for wdx by wdy and scaled to fit, keeping its shape.
type view struct{ x, y, dx, dy int }

// fit returns where something dx by dy goes in a w by h window: as big as
// it can be without changing its shape, in the middle.
func fit(w, h, dx, dy int) view {
	v := view{dx: w, dy: h}
	if w*dy > h*dx {
		v.dx = h * dx / dy
	} else {
		v.dy = w * dy / dx
	}
	v.x, v.y = (w-v.dx)/2, (h-v.dy)/2
	return v
}

// updateViews finds where the ui goes in the window as it is now.
func updateViews() {
	if w, h, err := window.SizeInPixels(); err == nil && w > 0 && h > 0 {
		pixelView = fit(int(w), int(h), wdx, wdy)
	}
	if w, h, err := window.Size(); err == nil && w > 0 && h > 0 {
		mouseView = fit(int(w), int(h), wdx, wdy)
	}
}

// windowSizes are the sizes offered for the window, all the shape of the
// ui so that it fills them.
var windowSizes = [][2]int{{1024, 750}, {1280, 938}, {1536, 1125}, {1792, 1313}, {2048, 1500}}

// fittingSizes returns the window sizes that fit on the screen the window
// is on, always at least the smallest.
func fittingSizes() [][2]int {
	sizes := windowSizes[:1]
	r, err := sdl.GetDisplayForWindow(window).UsableBounds()
	if err != nil {
		return sizes
	}
	for _, s := range windowSizes[1:] {
		if s[0] <= int(r.W) && s[1] <= int(r.H) {
			sizes = append(sizes, s)
		}
	}
	return sizes
}

// applySettings makes the window match s.  Call it on the main thread.
func applySettings(s base.Settings) {
	if err := window.SetSize(int32(s.Width), int32(s.Height)); err != nil {
		base.Warn().Printf("Unable to resize the window: %v", err)
	}
	if err := window.SetFullscreen(s.Fullscreen); err != nil {
		base.Warn().Printf("Unable to change full screen: %v", err)
	}
	if !s.Fullscreen {
		_ = window.SetPosition(sdl.WINDOWPOS_CENTERED, sdl.WINDOWPOS_CENTERED)
	}
}

// saveWindowSize keeps the size the window was dragged to for next time.
// Full screen and maximized windows aren't the size to open at, and not every
// window manager keeps to the minimum size.
func saveWindowSize(w, h int) {
	w, h = max(w, minWindow[0]), max(h, minWindow[1])
	s := base.GetSettings()
	if s.Fullscreen || window.Flags()&(sdl.WINDOW_FULLSCREEN|sdl.WINDOW_MAXIMIZED) != 0 ||
		(s.Width == w && s.Height == h) {
		return
	}
	s.Width, s.Height = w, h
	base.SetSettings(s)
}

// minWindow is the smallest the window goes.  Any smaller and the ui's text
// is too small to read.  Half the size the ui is laid out for.
var minWindow = [2]int{512, 375}

// wheelScale turns wheel ticks into the units the ui expects, which were tuned
// for the bigger deltas that OS X reports.
const wheelScale = 10

// openWindow opens a window with a legacy OpenGL context, the way s says.
// Call it on the main thread, then bindWindow on the render thread.
func openWindow(title string, s base.Settings) error {
	if err := sdl.LoadLibrary(sdl.Path()); err != nil {
		return fmt.Errorf("load SDL3: %w", err)
	}
	if err := sdl.Init(sdl.INIT_VIDEO); err != nil {
		return fmt.Errorf("init SDL: %w", err)
	}
	for _, a := range []struct {
		attr  sdl.GLAttr
		value int32
	}{
		{sdl.GL_DOUBLEBUFFER, 1},
		{sdl.GL_DEPTH_SIZE, 16},
		{sdl.GL_STENCIL_SIZE, 8},
	} {
		if err := sdl.GL_SetAttribute(a.attr, a.value); err != nil {
			return fmt.Errorf("set OpenGL attribute %v: %w", a.attr, err)
		}
	}
	var err error
	flags := sdl.WINDOW_OPENGL | sdl.WINDOW_RESIZABLE
	if s.Fullscreen {
		flags |= sdl.WINDOW_FULLSCREEN
	}
	window, err = sdl.CreateWindow(title, s.Width, s.Height, flags)
	if err != nil {
		return fmt.Errorf("create window: %w", err)
	}
	_ = window.SetMinimumSize(int32(minWindow[0]), int32(minWindow[1]))
	updateViews()
	glContext, err = sdl.GL_CreateContext(window)
	if err != nil {
		return fmt.Errorf("create OpenGL context: %w", err)
	}
	// Creating the context made it current here, let go of it so that the
	// render thread can have it.
	if err := sdl.GL_MakeCurrent(window, nil); err != nil {
		return fmt.Errorf("release OpenGL context: %w", err)
	}
	return nil
}

// bindWindow makes the window's OpenGL context current on the calling thread.
func bindWindow() error {
	if err := sdl.GL_MakeCurrent(window, glContext); err != nil {
		return fmt.Errorf("bind OpenGL context: %w", err)
	}
	// Not every driver can do vsync, and the game runs fine without it.
	_ = sdl.GL_SetSwapInterval(1)
	return nil
}

// hideCursor hides the cursor and locks it in place. The mouse keeps sending
// motion events while it's hidden.
func hideCursor(hide bool) {
	_ = window.SetRelativeMouseMode(hide)
}

// think feeds everything that happened since the last call to gin.
func think() {
	updateViews()
	var events []gin.OsEvent
	var event sdl.Event
	for sdl.PollEvent(&event) {
		switch event.Type {
		case sdl.EVENT_QUIT:
			quitWanted = true
			continue
		case sdl.EVENT_WINDOW_RESIZED:
			e := event.WindowEvent()
			saveWindowSize(int(e.Data1), int(e.Data2))
			continue
		}
		events = append(events, ginEvents(&event)...)
	}
	gin.In().Think(int64(sdl.Ticks()), false, events)
}

// ginEvents converts an SDL event to the matching gin events, if any.
func ginEvents(event *sdl.Event) []gin.OsEvent {
	switch event.Type {
	case sdl.EVENT_KEY_DOWN, sdl.EVENT_KEY_UP:
		e := event.KeyboardEvent()
		id, ok := ginKey(e.Key)
		if !ok || e.Repeat {
			return nil
		}
		return []gin.OsEvent{{KeyId: id, Press_amt: pressAmt(e.Down), Timestamp: ms(e.Timestamp)}}

	case sdl.EVENT_MOUSE_BUTTON_DOWN, sdl.EVENT_MOUSE_BUTTON_UP:
		e := event.MouseButtonEvent()
		id, ok := ginButtons[sdl.MouseButtonFlags(e.Button)]
		if !ok {
			return nil
		}
		return []gin.OsEvent{cursorEvent(id, pressAmt(e.Down), e.X, e.Y, e.Timestamp)}

	case sdl.EVENT_MOUSE_MOTION:
		e := event.MouseMotionEvent()
		// Dragging should move the house as far as the mouse moved over it.
		v := uiInWindow()
		return []gin.OsEvent{
			cursorEvent(gin.MouseXAxis, float64(e.Xrel)*float64(wdx)/float64(v.dx), e.X, e.Y, e.Timestamp),
			cursorEvent(gin.MouseYAxis, float64(e.Yrel)*float64(wdy)/float64(v.dy), e.X, e.Y, e.Timestamp),
		}

	case sdl.EVENT_MOUSE_WHEEL:
		e := event.MouseWheelEvent()
		if e.Y == 0 {
			return nil
		}
		return []gin.OsEvent{cursorEvent(gin.MouseWheelVertical, float64(e.Y)*wheelScale, e.MouseX, e.MouseY, e.Timestamp)}
	}
	return nil
}

// cursorEvent puts the cursor where it is on the ui.
func cursorEvent(id gin.KeyId, amt float64, x, y float32, ns uint64) gin.OsEvent {
	ux, uy := toUI(uiInWindow(), x, y)
	return gin.OsEvent{KeyId: id, Press_amt: amt, X: ux, Y: uy, Timestamp: ms(ns)}
}

// uiInWindow returns where the ui is in the window, in the window's units.
// Until there is a window the two are the same.
func uiInWindow() view {
	if mouseView.dx <= 0 || mouseView.dy <= 0 {
		return view{dx: wdx, dy: wdy}
	}
	return mouseView
}

// toUI turns a point in the window into one on the ui, flipping y since gin
// puts the origin in the lower left corner.
func toUI(v view, x, y float32) (int, int) {
	ux := (float64(x) - float64(v.x)) * float64(wdx) / float64(v.dx)
	uy := (float64(y) - float64(v.y)) * float64(wdy) / float64(v.dy)
	return int(ux), wdy - int(uy)
}

func pressAmt(down bool) float64 {
	if down {
		return 1
	}
	return 0
}

func ms(ns uint64) int64 {
	return int64(ns / 1e6)
}

// ginKey returns the gin key for an SDL key, or false if gin has no such key.
func ginKey(key sdl.Keycode) (gin.KeyId, bool) {
	if id, ok := ginKeys[key]; ok {
		return id, true
	}
	// Both use ascii for everything that's printable.
	switch {
	case key >= 'a' && key <= 'z', key >= '0' && key <= '9':
		return gin.KeyId(key), true
	}
	switch key {
	case ' ', '`', '[', ']', '\\', '-', '=', ';', '\'', ',', '.', '/':
		return gin.KeyId(key), true
	}
	return 0, false
}

var ginButtons = map[sdl.MouseButtonFlags]gin.KeyId{
	sdl.BUTTON_LEFT:   gin.MouseLButton,
	sdl.BUTTON_MIDDLE: gin.MouseMButton,
	sdl.BUTTON_RIGHT:  gin.MouseRButton,
}

var ginKeys = map[sdl.Keycode]gin.KeyId{
	sdl.K_BACKSPACE:    gin.Backspace,
	sdl.K_TAB:          gin.Tab,
	sdl.K_RETURN:       gin.Return,
	sdl.K_ESCAPE:       gin.Escape,
	sdl.K_F1:           gin.F1,
	sdl.K_F2:           gin.F2,
	sdl.K_F3:           gin.F3,
	sdl.K_F4:           gin.F4,
	sdl.K_F5:           gin.F5,
	sdl.K_F6:           gin.F6,
	sdl.K_F7:           gin.F7,
	sdl.K_F8:           gin.F8,
	sdl.K_F9:           gin.F9,
	sdl.K_F10:          gin.F10,
	sdl.K_F11:          gin.F11,
	sdl.K_F12:          gin.F12,
	sdl.K_CAPSLOCK:     gin.CapsLock,
	sdl.K_NUMLOCKCLEAR: gin.NumLock,
	sdl.K_SCROLLLOCK:   gin.ScrollLock,
	sdl.K_PRINTSCREEN:  gin.PrintScreen,
	sdl.K_PAUSE:        gin.Pause,
	sdl.K_LSHIFT:       gin.LeftShift,
	sdl.K_RSHIFT:       gin.RightShift,
	sdl.K_LCTRL:        gin.LeftControl,
	sdl.K_RCTRL:        gin.RightControl,
	sdl.K_LALT:         gin.LeftAlt,
	sdl.K_RALT:         gin.RightAlt,
	sdl.K_LGUI:         gin.LeftGui,
	sdl.K_RGUI:         gin.RightGui,
	sdl.K_RIGHT:        gin.Right,
	sdl.K_LEFT:         gin.Left,
	sdl.K_UP:           gin.Up,
	sdl.K_DOWN:         gin.Down,
	sdl.K_KP_DIVIDE:    gin.KeyPadDivide,
	sdl.K_KP_MULTIPLY:  gin.KeyPadMultiply,
	sdl.K_KP_MINUS:     gin.KeyPadSubtract,
	sdl.K_KP_PLUS:      gin.KeyPadAdd,
	sdl.K_KP_ENTER:     gin.KeyPadEnter,
	sdl.K_KP_PERIOD:    gin.KeyPadDecimal,
	sdl.K_KP_EQUALS:    gin.KeyPadEquals,
	sdl.K_KP_0:         gin.KeyPad0,
	sdl.K_KP_1:         gin.KeyPad1,
	sdl.K_KP_2:         gin.KeyPad2,
	sdl.K_KP_3:         gin.KeyPad3,
	sdl.K_KP_4:         gin.KeyPad4,
	sdl.K_KP_5:         gin.KeyPad5,
	sdl.K_KP_6:         gin.KeyPad6,
	sdl.K_KP_7:         gin.KeyPad7,
	sdl.K_KP_8:         gin.KeyPad8,
	sdl.K_KP_9:         gin.KeyPad9,
	sdl.K_DELETE:       gin.KeyDelete,
	sdl.K_HOME:         gin.KeyHome,
	sdl.K_INSERT:       gin.KeyInsert,
	sdl.K_END:          gin.KeyEnd,
	sdl.K_PAGEUP:       gin.KeyPageUp,
	sdl.K_PAGEDOWN:     gin.KeyPageDown,
}
