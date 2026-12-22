package kbd

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// A key cap is a 20 tall box in the muted color, and a group puts the caps of a
// combination on a row with 4 between them.
func TestCapsAndGroup(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Padding(20).Children(func() {
			Kbd(c, "⌘")
			Group(c, func() {
				Kbd(c, "⇧")
				Kbd(c, "⌘")
				Kbd(c, "P")
			})
		})
	}, 300, 120)
	r, ok := tt.Find("⌘")
	if !ok {
		t.Fatal("the cap is not drawn")
	}
	// Find gives the label's box, so the cap's own 20 tall box shows as the
	// muted fill above and below it.
	img := tt.Image()
	above := img.RGBAAt(int(r.X), int(r.Y-2))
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
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Padding(20).Children(func() {
			KbdWith(c, "S", Props{InTooltip: true})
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
