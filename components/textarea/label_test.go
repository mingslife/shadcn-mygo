package textarea

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	lb "github.com/mingslife/shadcn-mygo/components/label"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestLabelClickFocuses(t *testing.T) {
	value := ""
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Children(func() {
			ui.Column(c).Gap(8).Width(280).Children(func() {
				label := lb.Label(c, "Your message", lb.Props{})
				field := Textarea(c, &value, Props{Placeholder: "Type here."})
				lb.For(label, field)
			})
		})
	}, 320, 200)
	info, ok := tt.AccessByRole(ui.RoleTextField, "Your message")
	if !ok {
		t.Fatalf("textarea not named by label; texts %q", tt.Texts())
	}
	b := info.Bounds
	tt.Press(b.X+10, b.Y-14) // the label line above
	tt.Release(b.X+10, b.Y-14)
	tt.Advance(100 * time.Millisecond)
	tt.Type("hi")
	tt.Advance(100 * time.Millisecond)
	if value != "hi" {
		t.Errorf("typing after label click went nowhere: %q", value)
	}
}

func TestInvalidAccessibility(t *testing.T) {
	for _, invalid := range []bool{false, true} {
		value := ""
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Apply(c)
			Textarea(c, &value, Props{Invalid: invalid}).Label("Message")
		}, 320, 200)
		info, ok := tt.AccessByRole(ui.RoleTextField, "Message")
		if !ok || info.Invalid != invalid {
			t.Fatalf("Invalid=%v, accessibility=%+v", invalid, info)
		}
	}
}
