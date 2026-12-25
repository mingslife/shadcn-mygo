package radiogroup

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestLabelClickSelects(t *testing.T) {
	selected := ui.NewSignal("default")
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			Group(func() {
				Item(selected, "default", "Default", Props{})
				Item(selected, "comfortable", "Comfortable", Props{})
			})
		})
	}, 320, 200)
	info, ok := tt.AccessByRole(ui.RoleRadio, "Comfortable")
	if !ok {
		t.Fatal("no radio named Comfortable")
	}
	b := info.Bounds
	// Click the label text right of the circle.
	tt.ClickAt(ui.Point{X: b.X + b.W + 40, Y: b.Y + b.H/2})
	if selected.Peek() != "comfortable" {
		t.Errorf("selected = %q, want comfortable", selected.Peek())
	}
}

func TestSelectedColors(t *testing.T) {
	for _, tc := range []struct {
		name   string
		tokens theme.Tokens
	}{
		{"light", theme.Light()},
		{"dark", theme.Dark()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			selected := ui.NewSignal("monthly")
			tt := ui.NewTester(func() {
				theme.Apply()
				theme.WithTokens(tc.tokens, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Background(tc.tokens.Background)).Children(func() {
						ItemWithLabelWeight(selected, "monthly", "Monthly", Props{}, 400)
					})
				})
			}, 320, 200)
			info, ok := tt.AccessByRole(ui.RoleRadio, "Monthly")
			if !ok {
				t.Fatal("radio is not accessible by its label")
			}
			b := info.Bounds
			image := tt.Image()
			scale := float32(image.Bounds().Dx()) / 320
			fill := image.RGBAAt(int((b.X+3)*scale), int((b.Y+b.H/2)*scale))
			dot := image.RGBAAt(int((b.X+b.W/2)*scale), int((b.Y+b.H/2)*scale))
			close := func(x, y uint8) bool { d := int(x) - int(y); return d >= -20 && d <= 20 }
			if !close(fill.R, tc.tokens.Primary.R) || !close(dot.R, tc.tokens.PrimaryForeground.R) {
				t.Fatalf("selected radio colors fill=%v dot=%v, want primary=%v foreground=%v", fill, dot, tc.tokens.Primary, tc.tokens.PrimaryForeground)
			}
		})
	}
}
