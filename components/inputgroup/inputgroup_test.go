package inputgroup

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestGroupHoldsInput(t *testing.T) {
	value := ui.NewSignal("")
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(30)).Children(func() {
			InputGroup(value, Props{
				Width:       280,
				Placeholder: "Search...",
				Start:       func() { Text("$") },
				End:         func() { Text("USD") },
			})
		})
	}, 360, 200)
	if err := tt.Click(""); err != nil {
		// Clicking a placeholder by name can miss; focus the field by Tab.
		tt.Key(0, ui.KeyTab)
	}
	tt.Type("42")
	tt.Advance(100 * time.Millisecond)
	if value.Peek() != "42" {
		t.Errorf("value = %q, want 42 (input inside the group must take typing)", value.Peek())
	}
}

// BlockStart and BlockEnd draw a header above and a footer below the field.
func TestBlockAddons(t *testing.T) {
	value := ui.NewSignal("")
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			InputGroup(value, Props{
				Width:       300,
				Placeholder: "Enter amount",
				BlockStart:  func() { Text("Full Name") },
				BlockEnd:    func() { Text("USD") },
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
	if value.Peek() != "42" {
		t.Fatalf("value=%q, the field between the addons must take typing", value.Peek())
	}
	// The field row sits between the header and the footer.
	if !(head.Y < foot.Y && foot.Y-head.Y > 40) {
		t.Errorf("order wrong: head=%v foot=%v", head.Y, foot.Y)
	}
}

// Textarea swaps in the growing multi-line field inside the same shell.
func TestTextareaMode(t *testing.T) {
	value := ui.NewSignal("")
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			InputGroup(value, Props{
				Width:       300,
				Placeholder: "Write a comment...",
				Textarea:    true,
				BlockEnd:    func() { Text("0/280") },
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
	if value.Peek() != "hi" {
		t.Fatalf("value=%q", value.Peek())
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
	value := ui.NewSignal("")
	clicked := false
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			InputGroup(value, Props{
				Width: 280, Disabled: true, Invalid: true,
				End: func() {
					// TODO(mygo 1.0): this handler changes clicked, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
					ui.Button("Action").OnClick(func() {
						clicked = true
					})
				},
			})
		})
	}, 400, 200)
	if err := tt.Click("Action"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyTab)
	tt.Type("ignored")
	if clicked || value.Peek() != "" {
		t.Fatalf("disabled group accepted input: clicked=%v value=%q", clicked, value.Peek())
	}
	field, ok := tt.AccessByRole(ui.RoleTextField, "")
	if !ok || !field.Disabled || !field.Invalid {
		t.Fatalf("field accessibility state = %+v, found=%v", field, ok)
	}
}

func TestCustomControl(t *testing.T) {
	value := ui.NewSignal("")
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			Custom(Props{Width: 280, Textarea: true, BlockEnd: func() { Text("Footer") }}, func() ui.Element {
				// TODO(mygo 1.0): ui.TextAreaBase takes a signal in 1.0, not a pointer: keep value in a *ui.Signal and pass it
				return ui.TextAreaBase(value).Lines(3, 10).Style(s.MinHeight(64), s.Width(s.Fill), s.BorderWidth(0), s.BorderColor(s.Transparent), s.Background(s.Transparent)).Label("Custom field").FocusRing(false)

			})
		})
	}, 400, 240)
	tt.Key(0, ui.KeyTab)
	tt.Type("custom")
	tt.Frame()
	if value.Peek() != "custom" || !tt.HasText("Footer") {
		t.Fatalf("custom control value=%q texts=%q", value.Peek(), tt.Texts())
	}
	field, ok := tt.AccessByRole(ui.RoleTextField, "Custom field")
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
			value := ui.NewSignal("")
			tt := ui.NewTester(func() {
				theme.Apply()
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Direction(tc.dir).Children(func() {
					InputGroup(value, Props{
						Width: 280,
						Start: func() { Text("Start") },
						End:   func() { Text("End") },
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
