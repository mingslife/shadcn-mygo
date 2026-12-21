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

// Separators splits the cells into several groups, each dash between them.
func TestSeparators(t *testing.T) {
	value := "123456"
	tt := harness(&value, Props{Separators: []int{2, 4}})
	tt.Frame()
	a, _ := tt.Find("One-time code")
	_ = a
	// The two dashes draw as icons; the groups keep their rounded ends by
	// pixels differing at the seams. Assert all six digits show.
	for _, ch := range []string{"1", "2", "3", "4", "5", "6"} {
		if !tt.HasText(ch) {
			t.Errorf("cell %q is not drawn", ch)
		}
	}
}

// CellWidth/CellHeight/FontSize size the cells for the form demo.
func TestCellSize(t *testing.T) {
	value := "1"
	tt := harness(&value, Props{Length: 3, CellWidth: 44, CellHeight: 48, FontSize: 20})
	tt.Frame()
	r, ok := tt.Find("1")
	if !ok {
		t.Fatal("the digit is not drawn")
	}
	if r.H < 18 {
		t.Errorf("digit height=%v, want the larger font", r.H)
	}
}

func TestFilteredPasteAndSelection(t *testing.T) {
	value := ""
	tt := harness(&value, Props{Filter: Digits})
	if err := tt.Click("One-time code"); err != nil {
		t.Fatal(err)
	}
	tt.SetClipboard("1-2-3-4-5-6")
	tt.Key(ui.Cmd, ui.KeyV)
	if value != "123456" {
		t.Fatalf("filtered paste = %q, want 123456", value)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.SetClipboard("a9b8c")
	tt.Key(ui.Cmd, ui.KeyV)
	if value != "98" {
		t.Fatalf("replace selection = %q, want 98", value)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.SetClipboard("---")
	tt.Key(ui.Cmd, ui.KeyV)
	if value != "98" {
		t.Fatalf("rejected paste changed the value to %q", value)
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	if value != "123456" {
		t.Fatalf("undo = %q, want 123456", value)
	}
}

func TestUnicodeEditing(t *testing.T) {
	value := ""
	tt := harness(&value, Props{})
	if err := tt.Click("One-time code"); err != nil {
		t.Fatal(err)
	}
	tt.Type("é中😀")
	tt.Key(0, ui.KeyLeft)
	tt.Type("a")
	if value != "é中a😀" {
		t.Fatalf("unicode edit = %q", value)
	}
}

func TestEachCellFocusesInput(t *testing.T) {
	for i := range 6 {
		value := ""
		tt := harness(&value, Props{})
		tt.Frame()
		tt.ClickAt(240-108+float32(i)*36+18, 100)
		tt.Type("1")
		if value != "1" {
			t.Errorf("clicking cell %d did not focus the input", i)
		}
	}
}

func TestFilteredPasteRespectsUTF16Length(t *testing.T) {
	value := "a"
	tt := harness(&value, Props{Length: 3, Filter: func(r rune) bool { return r != '-' }})
	if err := tt.Click("One-time code"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnd)
	tt.SetClipboard("-😀x")
	tt.Key(ui.Cmd, ui.KeyV)
	if value != "a😀" {
		t.Fatalf("paste at UTF-16 limit = %q, want a😀", value)
	}
}

func TestSeparatorPositions(t *testing.T) {
	p := Props{Separator: 3, Separators: []int{0, 2, 4}}
	seps := p.separators()
	for _, tc := range []struct {
		pos  int
		want bool
	}{{0, false}, {2, true}, {3, false}, {4, true}} {
		if got := p.hasSep(seps, tc.pos); got != tc.want {
			t.Errorf("separator %d = %v, want %v", tc.pos, got, tc.want)
		}
	}
}

func TestRTLOrder(t *testing.T) {
	value := "123"
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Direction(ui.RightToLeft).Children(func() {
			Input(c, &value, Props{Length: 3})
		})
	}, 480, 200)
	first, ok := tt.Find("1")
	if !ok {
		t.Fatal("first cell missing")
	}
	last, ok := tt.Find("3")
	if !ok {
		t.Fatal("last cell missing")
	}
	if first.X <= last.X {
		t.Fatalf("RTL cells not reversed: first x=%v, last x=%v", first.X, last.X)
	}
}
