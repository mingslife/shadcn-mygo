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

func TestSelectedColors(t *testing.T) {
	for _, tc := range []struct {
		name   string
		tokens theme.Tokens
	}{
		{"light", theme.Light()},
		{"dark", theme.Dark()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			selected := "monthly"
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Apply(c)
				theme.WithTokens(c, tc.tokens, func() {
					ui.Column(c).Fill().Center().Background(tc.tokens.Background).Children(func() {
						ItemWithLabelWeight(c, &selected, "monthly", "Monthly", Props{}, 400)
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

// A description sits under the label, and the circle top aligns with it.
func TestDescriptionLayout(t *testing.T) {
	selected := "comfortable"
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Children(func() {
			Group(c, func() {
				With(c, &selected, "comfortable", LabelProps{
					Label: "Comfortable", Description: "More space between elements.",
				}, Props{})
			})
		})
	}, 360, 200)
	label, ok := tt.Find("Comfortable")
	if !ok {
		t.Fatal("label not drawn")
	}
	desc, ok := tt.Find("More space between elements.")
	if !ok {
		t.Fatal("description not drawn")
	}
	if desc.Y < label.Y+label.H {
		t.Errorf("description at y=%v overlaps label ending at %v", desc.Y, label.Y+label.H)
	}
	info, ok := tt.AccessByRole(ui.RoleRadio, "Comfortable")
	if !ok {
		t.Fatal("radio not named by its label")
	}
	if info.Bounds.Y > label.Y+2 {
		t.Errorf("circle at y=%v is not top aligned with label at %v", info.Bounds.Y, label.Y)
	}
}

// Clicking anywhere on a card selects its value.
func TestCardClickSelects(t *testing.T) {
	selected := "plus"
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Children(func() {
			Group(c, func() {
				With(c, &selected, "plus", LabelProps{Label: "Plus", Description: "For individuals.", Card: true}, Props{})
				With(c, &selected, "pro", LabelProps{Label: "Pro", Description: "For growing businesses.", Card: true}, Props{})
			}).Width(320)
		})
	}, 400, 240)
	title, ok := tt.Find("Pro")
	if !ok {
		t.Fatal("card title not drawn")
	}
	tt.Press(title.X+4, title.Y+4)
	tt.Release(title.X+4, title.Y+4)
	if selected != "pro" {
		t.Errorf("selected = %q, want pro", selected)
	}
}

// An invalid circle rings destructive and keeps primary when checked; its
// label takes the destructive color.
func TestInvalidColors(t *testing.T) {
	for _, checked := range []bool{false, true} {
		name := "unchecked"
		if checked {
			name = "checked"
		}
		t.Run(name, func(t *testing.T) {
			selected := "other"
			if checked {
				selected = "email"
			}
			tokens := theme.Light()
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Apply(c)
				theme.WithTokens(c, tokens, func() {
					ui.Column(c).Fill().Center().Background(tokens.Background).Children(func() {
						With(c, &selected, "email", LabelProps{Label: "Email only", Normal: true}, Props{Invalid: true})
					})
				})
			}, 320, 160)
			info, ok := tt.AccessByRole(ui.RoleRadio, "Email only")
			if !ok {
				t.Fatal("radio not accessible")
			}
			b := info.Bounds
			img := tt.Image()
			s := float32(img.Bounds().Dx()) / 320
			close := func(x, y uint8) bool { d := int(x) - int(y); return d >= -24 && d <= 24 }
			if checked {
				px := img.RGBAAt(int((b.X+2)*s), int((b.Y+b.H/2)*s))
				if !close(px.R, tokens.Primary.R) || !close(px.G, tokens.Primary.G) {
					t.Errorf("checked invalid circle = %+v, want primary", px)
				}
			} else {
				px := img.RGBAAt(int((b.X)*s), int((b.Y+b.H/2)*s))
				if px.R < px.G+40 {
					t.Errorf("unchecked invalid border = %+v, want destructive", px)
				}
			}
			// The ring shows just outside the circle.
			ring := img.RGBAAt(int((b.X-2)*s), int((b.Y+b.H/2)*s))
			if ring.R < ring.G+8 {
				t.Errorf("ring = %+v, want a destructive tint", ring)
			}
		})
	}
}
