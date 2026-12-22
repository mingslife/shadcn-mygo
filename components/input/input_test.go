package input

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func harness(t *testing.T, p Props) (*ui.Tester, *ui.Signal[string]) {
	t.Helper()
	value := ui.NewSignal("")
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(40)).Children(func() {
			Input(value, p).Style(s.Width(200))
		})
	}, 320, 200)
	return tt, value
}

func TestTypeUpdatesValue(t *testing.T) {
	tt, value := harness(t, Props{Placeholder: "Email"})
	if err := tt.Click(""); err == nil {
		// clicking empty name may fail; focus via Tab instead
		_ = err
	}
	tt.Key(0, ui.KeyTab)
	tt.Type("a@b.c")
	tt.Advance(100 * time.Millisecond)
	if value.Peek() != "a@b.c" {
		t.Errorf("value = %q, want a@b.c", value.Peek())
	}
}

func TestHeightIs32(t *testing.T) {
	tt, _ := harness(t, Props{})
	info, ok := tt.AccessByRole(ui.RoleTextField, "")
	if !ok {
		t.Skip("no text field role exposed; heights covered by button tests")
	}
	if info.Bounds.H != 32 {
		t.Errorf("height = %v, want 32", info.Bounds.H)
	}
}

// Password hides the value: the typed text never draws as itself.
func TestPassword(t *testing.T) {
	value := ui.NewSignal("")
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			Input(value, Props{Placeholder: "sk-...", Password: true}).Style(s.Width(240))
		})
	}, 400, 200)
	tt.Key(0, ui.KeyTab)
	tt.Type("secret")
	if value.Peek() != "secret" {
		t.Fatalf("value=%q", value.Peek())
	}
	if tt.HasText("secret") {
		t.Error("the password draws as plain text")
	}
}

// File draws the chooser look with the chosen name, or "No file chosen".
func TestFile(t *testing.T) {
	value := ui.NewSignal("")
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			Input(value, Props{File: true}).Style(s.Width(280))
		})
	}, 400, 200)
	tt.Frame()
	if !tt.HasText("Choose File") || !tt.HasText("No file chosen") {
		t.Fatal("the file input's look is missing")
	}
	value.Set("photo.png")
	tt.Frame()
	if !tt.HasText("photo.png") || tt.HasText("No file chosen") {
		t.Error("the chosen name does not replace the placeholder")
	}
}

func TestFileContentAlignsToStart(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		value := ui.NewSignal("")
		tt := ui.NewTester(func() {
			theme.Apply()
			ui.Column().Direction(direction).Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				Input(value, Props{File: true}).Style(s.Width(320))
			})
		}, 500, 200)
		outer, ok := tt.AccessByRole(ui.RoleButton, "")
		if !ok {
			t.Fatal("file input not found")
		}
		choose, ok := tt.Find("Choose File")
		if !ok {
			t.Fatal("file button text not found")
		}
		gap := choose.X - outer.Bounds.X
		if direction == ui.RightToLeft {
			gap = outer.Bounds.X + outer.Bounds.W - choose.X - choose.W
		}
		if gap < 0 || gap > 20 {
			t.Fatalf("direction=%v: content inset=%v, want at start of input", direction, gap)
		}
	}
}

func TestInvalidAndDisabledAccessibility(t *testing.T) {
	for _, tc := range []struct {
		name  string
		props Props
	}{
		{"invalid", Props{Invalid: true}},
		{"disabled", Props{Disabled: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt, value := harness(t, tc.props)
			info, ok := tt.AccessByRole(ui.RoleTextField, "")
			if !ok || info.Invalid != tc.props.Invalid || info.Disabled != tc.props.Disabled {
				t.Fatalf("accessibility state: %+v, found %v", info, ok)
			}
			if tc.props.Disabled {
				tt.Key(0, ui.KeyTab)
				tt.Type("ignored")
				if value.Peek() != "" {
					t.Fatalf("disabled input was edited: %q", value.Peek())
				}
			}
		})
	}
}

func TestFileChooserEvents(t *testing.T) {
	for _, disabled := range []bool{false, true} {
		value := ui.NewSignal("")
		clicks := 0
		tt := ui.NewTester(func() {
			theme.Apply()
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				Input(value, Props{File: true, Disabled: disabled, Invalid: true}).
					Style(s.Width(280)).OnClick(func() { clicks++ })
			})
		}, 400, 200)
		info, ok := tt.AccessByRole(ui.RoleButton, "")
		if !ok || !info.Invalid || info.Disabled != disabled {
			t.Fatalf("file accessibility state: %+v, found %v", info, ok)
		}
		tt.ClickAt(ui.Point{X: info.Bounds.X + 10, Y: info.Bounds.Y + info.Bounds.H/2})
		tt.Advance(100 * time.Millisecond)
		want := 1
		if disabled {
			want = 0
		}
		if clicks != want {
			t.Fatalf("disabled=%v: got %d clicks, want %d", disabled, clicks, want)
		}
	}
}
