package textarea

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	lb "github.com/mingslife/shadcn-mygo/components/label"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestLabelClickFocuses(t *testing.T) {
	value := ui.NewSignal("")
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Column().Style(s.Gap(8), s.Width(280)).Children(func() {
				label := lb.Label("Your message", lb.Props{})
				field := Textarea(value, Props{Placeholder: "Type here."})
				lb.For(label, field)
			})
		})
	}, 320, 200)
	info, ok := tt.AccessByRole(ui.RoleTextField, "Your message")
	if !ok {
		t.Fatalf("textarea not named by label; texts %q", tt.Texts())
	}
	b := info.Bounds
	tt.Press(ui.Point{X: b.X + 10, Y: b.Y - 14}, 0) // the label line above
	tt.Release(ui.Point{X: b.X + 10, Y: b.Y - 14})
	tt.Advance(100 * time.Millisecond)
	tt.Type("hi")
	tt.Advance(100 * time.Millisecond)
	if value.Get() != "hi" {
		t.Errorf("typing after label click went nowhere: %q", value.Get())
	}
}
