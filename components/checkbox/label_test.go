package checkbox

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestLabelTextToggles(t *testing.T) {
	checked := false
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Children(func() {
			WithLabel(c, &checked, "Accept terms and conditions", Props{Title: "Accept terms"})
		})
	}, 320, 200)
	// Click on the text, well right of the 16px box.
	info, ok := tt.AccessByRole(ui.RoleCheckBox, "Accept terms")
	if !ok {
		t.Fatal("no checkbox")
	}
	b := info.Bounds
	tt.Press(b.X+b.W+60, b.Y+b.H/2)
	tt.Release(b.X+b.W+60, b.Y+b.H/2)
	tt.Advance(100 * time.Millisecond)
	if !checked {
		t.Error("clicking the label text did not toggle")
	}
}

func TestBoxClickTogglesOnce(t *testing.T) {
	checked := false
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Children(func() {
			WithLabel(c, &checked, "Accept terms", Props{Title: "Accept terms"})
		})
	}, 320, 200)
	info, _ := tt.AccessByRole(ui.RoleCheckBox, "Accept terms")
	b := info.Bounds
	tt.Press(b.X+b.W/2, b.Y+b.H/2)
	tt.Release(b.X+b.W/2, b.Y+b.H/2)
	tt.Advance(100 * time.Millisecond)
	if !checked {
		t.Error("clicking the box did not leave it checked (double toggle?)")
	}
}
