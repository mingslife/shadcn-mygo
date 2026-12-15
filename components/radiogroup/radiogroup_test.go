package radiogroup

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestLabelClickSelects(t *testing.T) {
	selected := "default"
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Children(func() {
			Group(c, func() {
				Item(c, &selected, "default", "Default", Props{})
				Item(c, &selected, "comfortable", "Comfortable", Props{})
			})
		})
	}, 320, 200)
	info, ok := tt.AccessByRole(ui.RoleRadio, "Comfortable")
	if !ok {
		t.Fatal("no radio named Comfortable")
	}
	b := info.Bounds
	// Click the label text right of the circle.
	tt.Press(b.X+b.W+40, b.Y+b.H/2)
	tt.Release(b.X+b.W+40, b.Y+b.H/2)
	if selected != "comfortable" {
		t.Errorf("selected = %q, want comfortable", selected)
	}
}
