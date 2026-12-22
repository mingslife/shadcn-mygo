package inputgroup

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/button"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestGroupHoldsInput(t *testing.T) {
	value := ""
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Padding(30).Children(func() {
			InputGroup(c, &value, Props{
				Width:       280,
				Placeholder: "Search...",
				Start:       func() { Text(c, "$") },
				End:         func() { Text(c, "USD") },
			})
		})
	}, 360, 200)
	if err := tt.Click(""); err != nil {
		// Clicking a placeholder by name can miss; focus the field by Tab.
		tt.Key(0, ui.KeyTab)
	}
	tt.Type("42")
	tt.Advance(100 * time.Millisecond)
	if value != "42" {
		t.Errorf("value = %q, want 42 (input inside the group must take typing)", value)
	}
}

// BlockStart and BlockEnd draw a header above and a footer below the field.
func TestBlockAddons(t *testing.T) {
	value := ""
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Children(func() {
			InputGroup(c, &value, Props{
				Width:       300,
				Placeholder: "Enter amount",
				BlockStart:  func() { Text(c, "Full Name") },
				BlockEnd:    func() { Text(c, "USD") },
			})
		})
	}, 400, 240)
	tt.Frame()
	head, ok := tt.Find("Full Name")
	if !ok {
		t.Fatal("the header is not drawn")
	}
	foot, ok := tt.Find("USD")
	if !ok {
		t.Fatal("the footer is not drawn")
	}
	tt.Key(0, ui.KeyTab)
	tt.Type("42")
	tt.Frame()
	if value != "42" {
		t.Fatalf("value=%q, the field between the addons must take typing", value)
	}
	// The field row sits between the header and the footer.
	if !(head.Y < foot.Y && foot.Y-head.Y > 40) {
		t.Errorf("order wrong: head=%v foot=%v", head.Y, foot.Y)
	}
}

// Textarea swaps in the growing multi-line field inside the same shell.
func TestTextareaMode(t *testing.T) {
	value := ""
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Children(func() {
			InputGroup(c, &value, Props{
				Width:       300,
				Placeholder: "Write a comment...",
				Textarea:    true,
				BlockEnd:    func() { Text(c, "0/280") },
			})
		})
	}, 400, 300)
	tt.Frame()
	foot, ok := tt.Find("0/280")
	if !ok {
		t.Fatal("the footer is not drawn")
	}
	tt.Key(0, ui.KeyTab)
	tt.Type("hi")
	tt.Frame()
	if value != "hi" {
		t.Fatalf("value=%q", value)
	}
	// The typed text draws above the footer; the Tester's text index does
	// not cover text inputs, so count its pixels.
	img := tt.Image()
	dark := 0
	for y := int(foot.Y) - 70; y < int(foot.Y)-8; y++ {
		for x := 60; x < 200; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			if r < 20000 && g < 20000 && b < 20000 {
				dark++
			}
		}
	}
	if dark == 0 {
		t.Error("the typed text is not drawn above the footer")
	}
}

func TestDisabledAndInvalid(t *testing.T) {
	value := ""
	clicked := false
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Children(func() {
			InputGroup(c, &value, Props{
				Width: 280, Disabled: true, Invalid: true,
				End: func() {
					if ui.Button(c, "Action").Clicked() {
						clicked = true
					}
				},
			})
		})
	}, 400, 200)
	if err := tt.Click("Action"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyTab)
	tt.Type("ignored")
	if clicked || value != "" {
		t.Fatalf("disabled group accepted input: clicked=%v value=%q", clicked, value)
	}
	field, ok := tt.AccessByRole(ui.RoleTextField, "")
	if !ok || !field.Disabled || !field.Invalid {
		t.Fatalf("field accessibility state = %+v, found=%v", field, ok)
	}
}

func TestCustomControl(t *testing.T) {
	value := ""
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Children(func() {
			Custom(c, Props{Width: 280, Textarea: true, BlockEnd: func() { Text(c, "Footer") }}, func() ui.Element {
				return ui.TextAreaBase(c, &value).Lines(3, 10).MinHeight(64).
					FillWidth().Label("Custom field").FocusRing(false).
					Border(0, ui.Transparent).Background(ui.Transparent)
			})
		})
	}, 400, 240)
	tt.Key(0, ui.KeyTab)
	tt.Type("custom")
	tt.Frame()
	if value != "custom" || !tt.HasText("Footer") {
		t.Fatalf("custom control value=%q texts=%q", value, tt.Texts())
	}
	field, ok := tt.Access("Custom field")
	if !ok || !field.Focused {
		t.Fatalf("custom control did not take focus: %+v", field)
	}
}

func TestLogicalAddonPositions(t *testing.T) {
	for _, tc := range []struct {
		name string
		dir  ui.Direction
	}{
		{"ltr", ui.LeftToRight},
		{"rtl", ui.RightToLeft},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := ""
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Apply(c)
				ui.Column(c).Fill().Center().Direction(tc.dir).Children(func() {
					InputGroup(c, &value, Props{
						Width: 280,
						Start: func() { Text(c, "Start") },
						End:   func() { Text(c, "End") },
					})
				})
			}, 400, 200)
			start, a := tt.Find("Start")
			end, b := tt.Find("End")
			if !a || !b || ((start.X < end.X) != (tc.dir == ui.LeftToRight)) {
				t.Fatalf("unexpected addon positions: start=%+v end=%+v", start, end)
			}
		})
	}
}

// A button in an inline addon sits ~4px from the group's border, as
// has-[>button]:-mr-[0.3rem] pulls the addon's 8px padding toward it.
func TestButtonAddonPullsToBorder(t *testing.T) {
	value := ""
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Padding(30).Children(func() {
			InputGroup(c, &value, Props{
				Width: 280,
				End: func() {
					button.Button(c, "Search", button.ButtonProps{Variant: button.Secondary, Size: button.SizeXS})
				},
			})
		})
	}, 360, 200)
	tt.Advance(50 * time.Millisecond)
	btn, ok := tt.AccessByRole(ui.RoleButton, "Search")
	if !ok {
		t.Fatal("Search button not found")
	}
	// The group spans x=30..310; the button's right edge lands 4.2px in.
	gap := 310 - (btn.Bounds.X + btn.Bounds.W)
	if gap < 3.5 || gap > 5 {
		t.Errorf("button-to-border gap = %v, want ≈4.2", gap)
	}
}
