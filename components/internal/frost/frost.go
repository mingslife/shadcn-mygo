// Package frost paints a frosted, dimmed backdrop: what the window drew behind
// a modal, blurred and darkened, as CSS's backdrop-filter and bg-black/10 give
// the shadcn overlays. MyGo has no backdrop filter of its own, so a shader that
// reads the backdrop draws it instead, and the renderer captures that backdrop
// every frame, so what moves behind the modal shows through blurred.
package frost

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// frost draws the backdrop blurred and dimmed. The dim is a factor of the
// color rather than a mix over it: the shader works in premultiplied colors,
// where an alpha would not read as a share of black.
var frost = shader.MustCompile(`package main

var Dim float

func Fragment(dst vec4, pos vec2) vec4 {
	c := backdropAt(pos)
	return vec4(c.rgb*(1.0-Dim), 1.0)
}
`)

// Paint covers r with the backdrop blurred by sigma DIPs and dimmed by dim,
// from 0 for none to 1 for black.
func Paint(p *ui.Painter, r ui.Rect, sigma, dim float32) {
	frost.Draw(p, r, shader.Options{
		BackdropBlur: sigma,
		Uniforms:     map[string]any{"Dim": dim},
	})
}
