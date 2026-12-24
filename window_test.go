package main

import (
	"testing"

	"github.com/MobRulesGames/haunts/gin"
	"github.com/Zyko0/go-sdl3/sdl"
)

func TestGinKey(t *testing.T) {
	tests := []struct {
		name   string
		key    sdl.Keycode
		want   gin.KeyId
		wantOk bool
	}{
		{name: "letter", key: sdl.K_A, want: 'a', wantOk: true},
		{name: "digit", key: '7', want: '7', wantOk: true},
		{name: "punctuation", key: sdl.K_GRAVE, want: '`', wantOk: true},
		{name: "space isn't slash", key: sdl.K_SPACE, want: gin.Space, wantOk: true},
		{name: "keypad", key: sdl.K_KP_0, want: gin.KeyPad0, wantOk: true},
		{name: "delete", key: sdl.K_DELETE, want: gin.KeyDelete, wantOk: true},
		{name: "unsupported", key: 'é', wantOk: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := ginKey(tt.key)
			if got != tt.want || ok != tt.wantOk {
				t.Errorf("ginKey(%#x) = %v, %v, want %v, %v", tt.key, got, ok, tt.want, tt.wantOk)
			}
		})
	}
}

// gin panics on an event for a key it doesn't know, so everything that can be
// sent has to be registered.
func TestMappedKeysAreRegistered(t *testing.T) {
	for key, id := range ginKeys {
		if gin.In().GetKey(id) == nil {
			t.Errorf("SDL key %#x maps to the unknown gin key %d", key, id)
		}
	}
	for key := sdl.Keycode(0); key < 128; key++ {
		if id, ok := ginKey(key); ok && gin.In().GetKey(id) == nil {
			t.Errorf("SDL key %#x maps to the unknown gin key %d", key, id)
		}
	}
	for button, id := range ginButtons {
		if gin.In().GetKey(id) == nil {
			t.Errorf("SDL button %d maps to the unknown gin key %d", button, id)
		}
	}
}

func TestCursorEventFlipsY(t *testing.T) {
	oldX, oldY := wdx, wdy
	t.Cleanup(func() { wdx, wdy = oldX, oldY })
	wdx, wdy = 1024, 750
	got := cursorEvent(gin.MouseLButton, 1, 10, 50, 3_000_000)
	want := gin.OsEvent{KeyId: gin.MouseLButton, Press_amt: 1, X: 10, Y: 700, Timestamp: 3}
	if got != want {
		t.Errorf("cursorEvent = %+v, want %+v", got, want)
	}
}

func TestFit(t *testing.T) {
	tests := []struct {
		name string
		w, h int
		want view
	}{
		{"same size", 1024, 750, view{0, 0, 1024, 750}},
		{"twice as big", 2048, 1500, view{0, 0, 2048, 1500}},
		{"wide screen", 1920, 1080, view{223, 0, 1474, 1080}},
		{"tall", 1024, 1000, view{0, 125, 1024, 750}},
		{"smaller", 512, 375, view{0, 0, 512, 375}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := fit(tt.w, tt.h, 1024, 750); got != tt.want {
				t.Errorf("fit(%d, %d) = %+v, want %+v", tt.w, tt.h, got, tt.want)
			}
		})
	}
}

func TestToUI(t *testing.T) {
	oldX, oldY := wdx, wdy
	t.Cleanup(func() { wdx, wdy = oldX, oldY })
	wdx, wdy = 1024, 750
	tests := []struct {
		name         string
		v            view
		x, y         float32
		wantX, wantY int
	}{
		{"top left", view{0, 0, 1024, 750}, 0, 0, 0, 750},
		{"bottom right", view{0, 0, 1024, 750}, 1024, 750, 1024, 0},
		{"scaled up", view{0, 0, 2048, 1500}, 1024, 300, 512, 600},
		{"in a bar", view{223, 0, 1474, 1080}, 100, 540, -85, 375},
		{"middle of a wide screen", view{223, 0, 1474, 1080}, 960, 540, 512, 375},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			x, y := toUI(tt.v, tt.x, tt.y)
			if x != tt.wantX || y != tt.wantY {
				t.Errorf("toUI(%v, %v) = %d, %d, want %d, %d", tt.x, tt.y, x, y, tt.wantX, tt.wantY)
			}
		})
	}
}
