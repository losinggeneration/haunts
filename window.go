package main

import (
	"fmt"

	"github.com/MobRulesGames/haunts/gin"
	"github.com/Zyko0/go-sdl3/sdl"
)

// SDL wants the window, the events and the mouse handled on the main thread,
// while everything that touches OpenGL runs on the render thread.
var (
	window     *sdl.Window
	glContext  sdl.GLContext
	quitWanted bool // set once the user closes the window
)

// wheelScale turns wheel ticks into the units the ui expects, which were tuned
// for the bigger deltas that OS X reports.
const wheelScale = 10

// openWindow opens a window with a legacy OpenGL context. Call it on the main
// thread, then bindWindow on the render thread.
func openWindow(title string, dx, dy int) error {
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
	window, err = sdl.CreateWindow(title, dx, dy, sdl.WINDOW_OPENGL)
	if err != nil {
		return fmt.Errorf("create window: %w", err)
	}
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
	var events []gin.OsEvent
	var event sdl.Event
	for sdl.PollEvent(&event) {
		if event.Type == sdl.EVENT_QUIT {
			quitWanted = true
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
		return []gin.OsEvent{
			cursorEvent(gin.MouseXAxis, float64(e.Xrel), e.X, e.Y, e.Timestamp),
			cursorEvent(gin.MouseYAxis, float64(e.Yrel), e.X, e.Y, e.Timestamp),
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

// cursorEvent flips y, since gin puts the origin in the lower left corner.
func cursorEvent(id gin.KeyId, amt float64, x, y float32, ns uint64) gin.OsEvent {
	return gin.OsEvent{KeyId: id, Press_amt: amt, X: int(x), Y: wdy - int(y), Timestamp: ms(ns)}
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
