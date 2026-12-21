package render

import "github.com/go-gl/gl/v2.1/gl"

// NewTexture makes a mipmapped, repeating texture out of pix and leaves it
// bound. Each row of pix has to be padded to a multiple of 4 bytes, and format
// is the layout of both pix and the texture, like gl.RGBA. Call it on the
// render thread.
func NewTexture(dx, dy int, format uint32, pix []byte) uint32 {
	var tex uint32
	gl.GenTextures(1, &tex)
	SetTexture(tex, dx, dy, format, pix)
	return tex
}

// SetTexture is like NewTexture, but replaces the contents of tex.
func SetTexture(tex uint32, dx, dy int, format uint32, pix []byte) {
	gl.Enable(gl.TEXTURE_2D)
	gl.BindTexture(gl.TEXTURE_2D, tex)
	gl.TexEnvi(gl.TEXTURE_ENV, gl.TEXTURE_ENV_MODE, gl.MODULATE)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR_MIPMAP_LINEAR)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.LINEAR)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.REPEAT)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.REPEAT)
	gl.TexImage2D(gl.TEXTURE_2D, 0, int32(format), int32(dx), int32(dy), 0, format, gl.UNSIGNED_BYTE, gl.Ptr(pix))
	gl.GenerateMipmap(gl.TEXTURE_2D)
}
