package label

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	in "github.com/mingslife/shadcn-mygo/components/input"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestForClickFocusesInput(t *testing.T) {
	value := ""
	focused := false
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Children(func() {
			ui.Column(c).Gap(8).Width(240).Children(func() {
				l := Label(c, "Email", Props{})
				f := in.Input(c, &value, in.Props{})
				For(l, f)
				focused = f.Focused()
			})
		})
	}, 320, 200)
	// The label text sits above the field; click where "Email" renders.
	// Find it via the access tree: the input is named by the label.
	info, ok := tt.AccessByRole(ui.RoleTextField, "Email")
	if !ok {
		t.Fatalf("input not named by label; texts %q", tt.Texts())
	}
	b := info.Bounds
	tt.Press(b.X+10, b.Y-14) // the label line above the field
	tt.Release(b.X+10, b.Y-14)
	tt.Advance(100 * time.Millisecond)
	tt.Type("x")
	tt.Advance(100 * time.Millisecond)
	if value != "x" {
		t.Errorf("typing after label click went nowhere: value %q (focused %v)", value, focused)
	}
}
