package badge

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/direction"
	"github.com/mingslife/shadcn-mygo/theme"
)

var icon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M4 12h16"/></svg>`))

// The icon side shrinks to pl-1.5 (6), logical: in RTL the leading icon
// sits at the right, 6 from the edge, and the text 8 from the left.
func TestIconPaddingLogical(t *testing.T) {
	var rtl, ltrEnd ui.Element
	tt := ui.NewTester(func() {
		theme.Apply()
		direction.Provider(direction.RightToLeft, func() {
			ui.Column().Style(s.Width(320), s.Align(s.Center), s.Gap(8)).Children(func() {
				rtl = Badge("Verified", Props{Variant: Secondary, Icon: icon})
				ltrEnd = Badge("Bookmark", Props{Variant: Outline, Icon: icon, IconEnd: true})
			})
		})
	}, 320, 100)
	check := func(name string, e ui.Element, label string, leftOff, rightOff float32) {
		t.Helper()
		b := e.LayoutBounds()
		txt, ok := tt.Find(label)
		if !ok {
			t.Fatalf("%s: the label is not drawn", name)
		}
		// border 1 + padding 8 + text  (leading side)
		if off := txt.X - b.X; math.Abs(float64(off-leftOff)) > 0.5 {
			t.Errorf("%s: text starts %v from the left, want %v", name, off, leftOff)
		}
		// border 1 + icon padding 6 + glyph 12 + gap 4  (icon side)
		if off := b.X + b.W - (txt.X + txt.W); math.Abs(float64(off-rightOff)) > 0.5 {
			t.Errorf("%s: text ends %v from the right, want %v", name, off, rightOff)
		}
	}
	// In RTL the leading icon is on the right (6) and the trailing side is
	// the left (8).
	check("rtl start icon", rtl, "Verified", 9, 23)
	check("rtl end icon", ltrEnd, "Bookmark", 23, 9)
}
