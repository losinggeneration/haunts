package gui

import (
	"image"
	"image/color"
	"path/filepath"
	"testing"
)

func TestDrawText(t *testing.T) {
	MustLoadFontAs(filepath.Join("..", "data", "fonts", "tomnr.ttf"), "test")
	w := MakeTextLine("test", "", 100, 1, 1, 1, 1)
	draw := func(text string, dx, dy int) (*image.RGBA, int, int) {
		im := image.NewRGBA(image.Rect(0, 0, dx, dy))
		tx, ty := drawText(w.font, w.context, color.White, im, text)
		return im, tx, ty
	}
	tests := []struct {
		name string
		text string
	}{
		{name: "empty", text: ""},
		{name: "ascenders and descenders", text: "Things |gypj_"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, dx, dy := draw(tt.text, 1, 1)
			if dy < 10 || dy > 60 {
				t.Fatalf("height = %d, want something reasonable for 12 points", dy)
			}
			// Everything that gets drawn with room to spare has to be inside of
			// the size that was returned.
			im, _, _ := draw(tt.text, dx+50, dy+50)
			ink := false
			for y := range im.Bounds().Dy() {
				for x := range im.Bounds().Dx() {
					if im.RGBAAt(x, y).A == 0 {
						continue
					}
					ink = true
					if x > dx || y >= dy {
						t.Fatalf("drew at (%d, %d), outside of %dx%d", x, y, dx, dy)
					}
				}
			}
			if ink != (tt.text != "") {
				t.Errorf("drew something: %t", ink)
			}
		})
	}
}
