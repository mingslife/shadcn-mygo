package field

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	in "github.com/mingslife/shadcn-mygo/components/input"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestLabelClickFocusesControl(t *testing.T) {
	value := ui.NewSignal("")
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			Field(Props{Label: "Email", Description: "We never share it."}, func() ui.Element {
				return in.Input(value, in.Props{Placeholder: "m@example.com"})
			}).Style(s.Width(260))
		})
	}, 320, 240)
	info, ok := tt.AccessByRole(ui.RoleTextField, "Email")
	if !ok {
		t.Fatalf("control not named by the field label; texts %q", tt.Texts())
	}
	b := info.Bounds
	tt.Press(ui.Point{X: b.X + 10, Y: b.Y - 18}, 0)
	tt.Release(ui.Point{X: b.X + 10, Y: b.Y - 18})
	tt.Advance(100 * time.Millisecond)
	tt.Type("hi")
	tt.Advance(100 * time.Millisecond)
	if value.Get() != "hi" {
		t.Errorf("typing after the label click went nowhere: %q", value.Get())
	}
}
