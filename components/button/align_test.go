package button

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/direction"
	"github.com/mingslife/shadcn-mygo/theme"
)

var arrow = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M5 12h14"/><path d="m12 5 7 7-7 7"/></svg>`))

// The icon-side padding is logical: in RTL the trailing icon sits 8 from
// the left edge and the text 10 from the right, as the ui-rtl variant's
// pl/pr swap does.
func TestRTLIconPadding(t *testing.T) {
	var b ui.Element
	tt := ui.NewTester(func() {
		theme.Apply()
		direction.Provider(direction.RightToLeft, func() {
			ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				b = Button("Send", ButtonProps{Variant: Outline, Icon: arrow, IconEnd: true})
			})
		})
	}, 320, 100)
	r := b.LayoutBounds()
	txt, ok := tt.Find("Send")
	if !ok {
		t.Fatal("the label is not drawn")
	}
	// border 1 + icon padding 8 + glyph 16 + gap 6
	if off := txt.X - r.X; math.Abs(float64(off-31)) > 0.5 {
		t.Errorf("text starts %v from the button's left, want 31", off)
	}
	// border 1 + text-side padding 10
	if off := r.X + r.W - (txt.X + txt.W); math.Abs(float64(off-11)) > 0.5 {
		t.Errorf("text ends %v from the button's right, want 11", off)
	}
}

// nova's base radius is rounded-lg (10); xs and sm drop to radius-md (8).
// Sample a pixel just inside a 10 radius's arc: filled on the 8 radius
// button, page on the 10.
func TestRadiusBySize(t *testing.T) {
	var def, sm ui.Element
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			def = Button("Default", ButtonProps{})
			sm = Button("Small", ButtonProps{Size: SizeSM})
		})
	}, 320, 120)
	img := tt.Image()
	scale := float32(img.Bounds().Dx()) / 320
	sample := func(b ui.Rect) uint8 {
		px := img.RGBAAt(int((b.X+1.5)*scale), int((b.Y+4.5)*scale))
		return px.R
	}
	// The primary fill is near black; the page is white.
	if got := sample(def.LayoutBounds()); got < 100 {
		t.Errorf("default corner pixel R=%d, want light (radius 10 cuts it)", got)
	}
	if got := sample(sm.LayoutBounds()); got > 80 {
		t.Errorf("sm corner pixel R=%d, want dark (radius 8 fills it)", got)
	}
}
