package inputotp

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func harness(value *ui.Signal[string], p Props) *ui.Tester {
	return ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			Input(value, p)
		})
	}, 480, 200)
}

// Typing fills the cells one rune at a time, and backspace empties the last.
func TestTypeAndEdit(t *testing.T) {
	value := ui.NewSignal("")
	tt := harness(value, Props{})
	if err := tt.Click("One-time code"); err != nil {
		t.Fatal(err)
	}
	tt.Type("123")
	if value.Get() != "123" {
		t.Fatalf("value=%q, want 123", value.Get())
	}
	for _, ch := range []string{"1", "2", "3"} {
		if !tt.HasText(ch) {
			t.Errorf("cell %q is not drawn", ch)
		}
	}
	tt.Key(0, ui.KeyBackspace)
	if value.Get() != "12" || tt.HasText("3") {
		t.Fatalf("after backspace value=%q, cell 3 shown=%v", value, tt.HasText("3"))
	}
}

// MaxLength stops the code at the cell count.
func TestMaxLength(t *testing.T) {
	value := ui.NewSignal("")
	tt := harness(value, Props{Length: 4})
	if err := tt.Click("One-time code"); err != nil {
		t.Fatal(err)
	}
	tt.Type("123456")
	if value.Get() != "1234" {
		t.Fatalf("value=%q, want 1234", value.Get())
	}
}

// The filter drops refused runes even from a paste.
func TestFilter(t *testing.T) {
	value := ui.NewSignal("")
	tt := harness(value, Props{Filter: Digits})
	if err := tt.Click("One-time code"); err != nil {
		t.Fatal(err)
	}
	tt.Type("1a2b3c")
	if value.Get() != "123" {
		t.Fatalf("value=%q, want the digits only", value.Get())
	}
}

// Disabled stops the typing.
func TestDisabled(t *testing.T) {
	value := ui.NewSignal("")
	tt := harness(value, Props{Disabled: true})
	tt.ClickAt(ui.Point{X: 240, Y: 100})
	tt.Type("12")
	if value.Get() != "" {
		t.Fatalf("the disabled input took %q", value.Get())
	}
}
