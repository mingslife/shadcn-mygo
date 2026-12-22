package kbd

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// A key cap is a 20 tall box in the muted color, and a group puts the caps of a
// combination on a row with 4 between them.
func TestCapsAndGroup(t *testing.T) {
	var capEl ui.Element
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
			capEl = Kbd("⌘")
			Group(func() {
				Kbd("⇧")
				Kbd("⌘")
				Kbd("P")
			})
		})
	}, 300, 120)
	r, ok := tt.Find("⌘")
	if !ok {
		t.Fatal("the cap is not drawn")
	}
	b := capEl.LayoutBounds()
	img := tt.Image()
	above := img.RGBAAt(int(b.X+2), int(b.Y+1))
	if above.R > 250 && above.G > 250 && above.B > 250 {
		t.Errorf("the cap has no box around its label: %+v", above)
	}
	for _, k := range []string{"⇧", "P"} {
		if !tt.HasText(k) {
			t.Errorf("%q is not drawn in the group", k)
		}
	}
	p, _ := tt.Find("P")
	if p.X <= r.X {
		t.Errorf("the grouped caps are not to the right of the lone one: %v", p.X)
	}
}

// InTooltip swaps the muted fill for a translucent wash of the background and
// the background color as text, so the cap reads on the tooltip's surface.
func TestInTooltip(t *testing.T) {
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
			KbdWith("S", Props{InTooltip: true})
		})
	}, 300, 120)
	r, ok := tt.Find("S")
	if !ok {
		t.Fatal("the cap is not drawn")
	}
	img := tt.Image()
	// The label takes the background color (white in light), not muted gray.
	at := img.RGBAAt(int(r.X+1), int(r.Y+r.H/2))
	if at.R < 200 || at.G < 200 || at.B < 200 {
		t.Errorf("the tooltip cap's text is not the background color: %+v", at)
	}
}
