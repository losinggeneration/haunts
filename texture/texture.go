package texture

import (
	"github.com/MobRulesGames/haunts/render"
	"github.com/go-gl/gl/v2.1/gl"
)

var error_texture uint32

func makeErrorTexture() {
	transparent := []byte{0, 0, 0, 0}
	error_texture = render.NewTexture(1, 1, gl.RGBA, transparent)
}
