package inputotp

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func harness(value *string, p Props) *ui.Tester {
	return ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Children(func() {
			Input(c, value, p)
		})
	}, 480, 200)
}

// Typing fills the cells one rune at a time, and backspace empties the last.
func TestTypeAndEdit(t *testing.T) {
	value := ""
	tt := harness(&value, Props{})
	if err := tt.Click("One-time code"); err != nil {
		t.Fatal(err)
	}
	tt.Type("123")
	if value != "123" {
		t.Fatalf("value=%q, want 123", value)
	}
	for _, ch := range []string{"1", "2", "3"} {
		if !tt.HasText(ch) {
			t.Errorf("cell %q is not drawn", ch)
		}
	}
	tt.Key(0, ui.KeyBackspace)
	if value != "12" || tt.HasText("3") {
		t.Fatalf("after backspace value=%q, cell 3 shown=%v", value, tt.HasText("3"))
	}
}

// MaxLength stops the code at the cell count.
func TestMaxLength(t *testing.T) {
	value := ""
	tt := harness(&value, Props{Length: 4})
	if err := tt.Click("One-time code"); err != nil {
		t.Fatal(err)
	}
	tt.Type("123456")
	if value != "1234" {
		t.Fatalf("value=%q, want 1234", value)
	}
}

// The filter drops refused runes even from a paste.
func TestFilter(t *testing.T) {
	value := ""
	tt := harness(&value, Props{Filter: Digits})
	if err := tt.Click("One-time code"); err != nil {
		t.Fatal(err)
	}
	tt.Type("1a2b3c")
	if value != "123" {
		t.Fatalf("value=%q, want the digits only", value)
	}
}

// Disabled stops the typing.
func TestDisabled(t *testing.T) {
	value := ""
	tt := harness(&value, Props{Disabled: true})
	tt.ClickAt(240, 100)
	tt.Type("12")
	if value != "" {
		t.Fatalf("the disabled input took %q", value)
	}
}
