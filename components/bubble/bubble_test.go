package bubble

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// The group draws its bubbles on their sides, with the reaction chips.
func TestSidesAndReactions(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Padding(16).Children(func() {
			Group(c, func() {
				Bubble(c, Props{Variant: Muted}, "Hey there!")
				Bubble(c, Props{Align: End, Reactions: "👍 2"}, "Hello! How can I help?")
			})
		})
	}, 480, 240)
	in, _ := tt.Find("Hey there!")
	out, _ := tt.Find("Hello! How can I help?")
	if in.X >= out.X {
		t.Fatalf("the start bubble at x=%v is not left of the end one at %v", in.X, out.X)
	}
	tk := theme.Light()
	img := tt.Image()
	// The end bubble paints the primary fill somewhere on its row.
	found := false
	y := int(out.Y + out.H/2)
	for x := int(out.X); x < int(out.X+out.W); x++ {
		p := img.RGBAAt(x, y+10)
		if p.R == tk.Primary.R && p.G == tk.Primary.G && p.B == tk.Primary.B {
			found = true
			break
		}
	}
	if !found {
		t.Error("the default balloon does not paint the primary fill")
	}
	if !tt.HasText("👍 2") {
		t.Error("the reaction chip is not drawn")
	}
}
