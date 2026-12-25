package label

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	in "github.com/mingslife/shadcn-mygo/components/input"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestForClickFocusesInput(t *testing.T) {
	value := ui.NewSignal("")
	focused := false
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Column().Style(s.Gap(8), s.Width(240)).Children(func() {
				l := Label("Email", Props{})
				f := in.Input(value, in.Props{})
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
	tt.Press(ui.Point{X: b.X + 10, Y: b.Y - 14}, 0) // the label line above the field
	tt.Release(ui.Point{X: b.X + 10, Y: b.Y - 14})
	tt.Advance(100 * time.Millisecond)
	tt.Type("x")
	tt.Advance(100 * time.Millisecond)
	if value.Get() != "x" {
		t.Errorf("typing after label click went nowhere: value %q (focused %v)", value, focused)
	}
}
