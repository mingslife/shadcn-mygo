package checkbox

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestClickTogglesAndPaintsPrimary(t *testing.T) {
	checked := false
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Children(func() {
			Checkbox(c, &checked, Props{Title: "Accept"})
		})
	}, 320, 200)
	info, ok := tt.AccessByRole(ui.RoleCheckBox, "Accept")
	if !ok {
		t.Fatal("no checkbox named Accept")
	}
	b := info.Bounds
	tt.Press(b.X+b.W/2, b.Y+b.H/2)
	tt.Release(b.X+b.W/2, b.Y+b.H/2)
	tt.Advance(time.Second)
	if !checked {
		t.Fatal("click did not toggle")
	}
	img := tt.Image()
	s := float32(img.Bounds().Dx()) / 320
	// Sample the bottom-left inner corner: away from the check glyph and
	// the press hover wash.
	px := img.RGBAAt(int((b.X+2)*s), int((b.Y+b.H-2)*s))
	got := ui.RGB(px.R, px.G, px.B)
	want := theme.Light().Primary
	d := func(x, y uint8) bool { v := int(x) - int(y); return v >= -20 && v <= 20 }
	if !d(got.R, want.R) || !d(got.G, want.G) || !d(got.B, want.B) {
		t.Errorf("checked fill = %+v, want Primary %+v", got, want)
	}
}

func TestLabelClickToggles(t *testing.T) {
	checked := false
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Children(func() {
			With(c, &checked, LabelProps{
				Label:       "Accept terms",
				Description: "By clicking you agree.",
			}, Props{})
		})
	}, 320, 200)
	r, ok := tt.Find("Accept terms")
	if !ok {
		t.Fatal("no label")
	}
	tt.Press(r.X+r.W/2, r.Y+r.H/2)
	tt.Release(r.X+r.W/2, r.Y+r.H/2)
	tt.Advance(time.Second)
	if !checked {
		t.Fatal("label click did not toggle")
	}
}

func TestCardClickToggles(t *testing.T) {
	checked := false
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Children(func() {
			With(c, &checked, LabelProps{
				Label:       "Enable notifications",
				Description: "You can change this at any time.",
				Card:        true,
			}, Props{})
		})
	}, 360, 200)
	// Click the description: the whole card toggles, as the wrapping label.
	r, ok := tt.Find("You can change this at any time.")
	if !ok {
		t.Fatal("no description")
	}
	tt.Press(r.X+r.W/2, r.Y+r.H/2)
	tt.Release(r.X+r.W/2, r.Y+r.H/2)
	tt.Advance(time.Second)
	if !checked {
		t.Fatal("card click did not toggle")
	}
}
