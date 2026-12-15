package field

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	in "github.com/mingslife/shadcn-mygo/components/input"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestLabelClickFocusesControl(t *testing.T) {
	value := ""
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Children(func() {
			Field(c, Props{Label: "Email", Description: "We never share it."}, func() ui.Element {
				return in.Input(c, &value, in.Props{Placeholder: "m@example.com"})
			}).Width(260)
		})
	}, 320, 240)
	info, ok := tt.AccessByRole(ui.RoleTextField, "Email")
	if !ok {
		t.Fatalf("control not named by the field label; texts %q", tt.Texts())
	}
	b := info.Bounds
	tt.Press(b.X+10, b.Y-18)
	tt.Release(b.X+10, b.Y-18)
	tt.Advance(100 * time.Millisecond)
	tt.Type("hi")
	tt.Advance(100 * time.Millisecond)
	if value != "hi" {
		t.Errorf("typing after the label click went nowhere: %q", value)
	}
}
