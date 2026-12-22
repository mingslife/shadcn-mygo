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
	if value.Peek() != "123" {
		t.Fatalf("value=%q, want 123", value.Peek())
	}
	tt.Key(0, ui.KeyBackspace)
	if value.Peek() != "12" {
		t.Fatalf("after backspace value=%q, want 12", value.Peek())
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
	if value.Peek() != "1234" {
		t.Fatalf("value=%q, want 1234", value.Peek())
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
	if value.Peek() != "123" {
		t.Fatalf("value=%q, want the digits only", value.Peek())
	}
}

// Disabled stops the typing.
func TestDisabled(t *testing.T) {
	value := ui.NewSignal("")
	tt := harness(value, Props{Disabled: true})
	tt.ClickAt(ui.Point{X: 240, Y: 100})
	tt.Type("12")
	if value.Peek() != "" {
		t.Fatalf("the disabled input took %q", value.Peek())
	}
}

// Separators splits the cells into several groups, each dash between them.
func TestSeparators(t *testing.T) {
	value := ui.NewSignal("123456")
	tt := harness(value, Props{Separators: []int{2, 4}})
	tt.Frame()
	a, _ := tt.Find("One-time code")
	_ = a
	grouped, _ := tt.Find("One-time code")
	plain := harness(value, Props{})
	plain.Frame()
	ungrouped, _ := plain.Find("One-time code")
	if grouped.W <= ungrouped.W {
		t.Errorf("grouped width=%v, want wider than ungrouped %v", grouped.W, ungrouped.W)
	}
}

// CellWidth/CellHeight/FontSize size the cells for the form demo.
func TestCellSize(t *testing.T) {
	value := ui.NewSignal("1")
	big := harness(value, Props{Length: 3, FontSize: 24})
	big.Frame()
	br, ok := big.Find("One-time code")
	if !ok {
		t.Fatal("the input is not drawn")
	}
	small := harness(value, Props{Length: 3, FontSize: 14})
	small.Frame()
	sr, _ := small.Find("One-time code")
	if br.H <= sr.H {
		t.Errorf("font 24 height=%v, want taller than font 14 height=%v", br.H, sr.H)
	}
}

func TestFilteredPasteAndSelection(t *testing.T) {
	value := ui.NewSignal("")
	tt := harness(value, Props{Filter: Digits})
	if err := tt.Click("One-time code"); err != nil {
		t.Fatal(err)
	}
	tt.SetClipboard("1-2-3-4-5-6")
	tt.Key(ui.Cmd, ui.KeyV)
	if value.Peek() != "123456" {
		t.Fatalf("filtered paste = %q, want 123456", value.Peek())
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.SetClipboard("a9b8c")
	tt.Key(ui.Cmd, ui.KeyV)
	if value.Peek() != "98" {
		t.Fatalf("replace selection = %q, want 98", value.Peek())
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.SetClipboard("---")
	tt.Key(ui.Cmd, ui.KeyV)
	if value.Peek() != "98" {
		t.Fatalf("rejected paste changed the value to %q", value.Peek())
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	if value.Peek() != "123456" {
		t.Fatalf("undo = %q, want 123456", value.Peek())
	}
}

func TestUnicodeEditing(t *testing.T) {
	value := ui.NewSignal("")
	tt := harness(value, Props{Length: 6})
	if err := tt.Click("One-time code"); err != nil {
		t.Fatal(err)
	}
	// The alphanumeric default takes ASCII letters and digits only, with
	// full-width forms folded to ASCII.
	tt.Type("１２a")
	if value.Peek() != "12a" {
		t.Fatalf("filtered input = %q, want 12a", value.Peek())
	}
	// Typing over a box replaces what it holds, as a code field does.
	tt.Key(0, ui.KeyLeft)
	tt.Type("x")
	if value.Peek() != "12x" {
		t.Fatalf("edit at caret = %q, want 12x", value.Peek())
	}
}

func TestEachCellFocusesInput(t *testing.T) {
	for i := range 6 {
		value := ui.NewSignal("")
		tt := harness(value, Props{})
		tt.Frame()
		tt.ClickAt(ui.Point{X: 240 - 108 + float32(i)*36 + 18, Y: 100})
		tt.Type("1")
		if value.Peek() != "1" {
			t.Errorf("clicking cell %d did not focus the input", i)
		}
	}
}

func TestFilteredPasteRespectsUTF16Length(t *testing.T) {
	value := ui.NewSignal("a")
	tt := harness(value, Props{Length: 3, Filter: func(r rune) bool { return r != '-' }})
	if err := tt.Click("One-time code"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnd)
	tt.SetClipboard("-😀x")
	tt.Key(ui.Cmd, ui.KeyV)
	if value.Peek() != "a😀" {
		t.Fatalf("paste at UTF-16 limit = %q, want a😀", value.Peek())
	}
}

func TestSeparatorPositions(t *testing.T) {
	p := Props{Length: 6, Separator: 3, Separators: []int{0, 2, 4}}
	got := p.groups(6)
	want := []int{2, 2, 2}
	if len(got) != len(want) {
		t.Fatalf("groups = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("groups = %v, want %v", got, want)
		}
	}
	if g := (Props{Length: 6, Separator: 3}).groups(6); len(g) != 2 || g[0] != 3 || g[1] != 3 {
		t.Fatalf("single separator groups = %v, want [3 3]", g)
	}
}

func TestRTLOrder(t *testing.T) {
	// One-time codes read left to right even in an RTL layout, so typing
	// keeps its order.
	value := ui.NewSignal("")
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Direction(ui.RightToLeft).Children(func() {
			Input(value, Props{Length: 3})
		})
	}, 480, 200)
	if err := tt.Click("One-time code"); err != nil {
		t.Fatal(err)
	}
	tt.Type("123")
	if value.Peek() != "123" {
		t.Fatalf("value = %q, want 123", value.Peek())
	}
}
