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

// CellWidth and CellHeight size the cells independently of the font.
func TestCellSize(t *testing.T) {
	value := ui.NewSignal("1")
	big := harness(value, Props{Length: 3, CellWidth: 44, CellHeight: 48, FontSize: 20})
	big.Frame()
	br, ok := big.Find("One-time code")
	if !ok {
		t.Fatal("the input is not drawn")
	}
	small := harness(value, Props{Length: 3})
	small.Frame()
	sr, _ := small.Find("One-time code")
	if br.W != 132 || br.H != 48 || sr.W != 96 || sr.H != 32 {
		t.Errorf("large=%+v, default=%+v; want 132x48 and 96x32", br, sr)
	}
}

func TestCellsShareEdges(t *testing.T) {
	for _, p := range []Props{{}, {Separators: []int{2, 4}}} {
		tt := harness(ui.NewSignal(""), p)
		bounds, ok := tt.Find("One-time code")
		groups := p.groups(6)
		if !ok || bounds.W != 6*32+float32(len(groups)-1)*8 {
			t.Fatalf("unexpected input bounds: %+v", bounds)
		}
		img := tt.Image()
		scale := float32(img.Bounds().Dx()) / 480
		pixel := func(x, y float32) [4]uint8 {
			c := img.RGBAAt(int((bounds.X+x)*scale), int((bounds.Y+y)*scale))
			return [4]uint8{c.R, c.G, c.B, c.A}
		}
		left := float32(0)
		for _, count := range groups {
			right := left + float32(count)*32
			if pixel(left, 0) != pixel(-1, 0) || pixel(right-1, 0) != pixel(-1, 0) {
				t.Fatalf("group %v..%v is missing rounded corners", left, right)
			}
			for i := 1; i < count; i++ {
				x := left + float32(i*32)
				if pixel(x, 0) != pixel(x-4, 0) || pixel(x-1, 16) == pixel(x, 16) || pixel(x, 16) != pixel(x+4, 16) {
					t.Fatalf("cell join at %v should have a continuous top and a single divider", x)
				}
			}
			left = right + 8
		}
	}
}

func TestBackgroundAndRings(t *testing.T) {
	for _, invalid := range []bool{false, true} {
		tt := harness(ui.NewSignal(""), Props{Invalid: invalid})
		for _, dark := range []bool{false, true} {
			tt.SetDark(dark)
			tt.Frame()
			b, ok := tt.Find("One-time code")
			if !ok {
				t.Fatal("missing OTP")
			}
			img := tt.Image()
			scale := float32(img.Bounds().Dx()) / 480
			at := func(y float32) uint8 {
				return img.RGBAAt(int((b.X+16)*scale), int((b.Y+y)*scale)).G
			}
			page, fill := at(-5), at(16)
			if (!dark && fill != page) || (dark && (fill <= page || fill > page+15)) {
				t.Errorf("dark=%v: page=%d fill=%d", dark, page, fill)
			}
			if (at(-2) != page) != invalid || at(-4) != page {
				t.Errorf("dark=%v invalid=%v: unexpected group ring", dark, invalid)
			}
		}
	}
}

func TestActiveSlotRing(t *testing.T) {
	tt := harness(ui.NewSignal(""), Props{})
	b, _ := tt.Find("One-time code")
	tt.ClickAt(ui.Point{X: b.X + 16, Y: b.Y + 16})
	check := func(index int) {
		t.Helper()
		tt.Frame()
		img := tt.Image()
		scale := float32(img.Bounds().Dx()) / 480
		at := func(x, y float32) uint8 {
			return img.RGBAAt(int((b.X+x)*scale), int((b.Y+y)*scale)).R
		}
		page := at(0, -6)
		for i := range 6 {
			if (at(float32(i*32+16), -2) != page) != (i == index) {
				t.Fatalf("expected ring only on slot %d; slot %d differs", index, i)
			}
		}
		x := float32(index * 32)
		if (at(x-2, -2) == page) != (index == 0) || (at(x+33, -2) == page) != (index == 5) {
			t.Fatalf("wrong outer corners on slot %d", index)
		}
	}
	check(0)
	tt.Type("12")
	check(2)
	tt.Key(0, ui.KeyLeft)
	check(1)
	tt.Type("345678")
	check(5)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	check(0)
	for i := 1; i <= 6; i++ {
		tt.Type("1")
		check(min(i, 5))
	}
	tt.Key(0, ui.KeyBackspace)
	tt.Key(0, ui.KeyBackspace)
	check(4)
	tt.Type("11")
	check(5)
}

func TestBackspaceFromLastDigit(t *testing.T) {
	for _, tc := range []struct {
		code  string
		props Props
	}{
		{"123456", Props{}},
		{"111111", Props{Separators: []int{2, 4}}},
		{"123", Props{}},
		{"6", Props{}},
	} {
		t.Run(tc.code, func(t *testing.T) {
			value := ui.NewSignal(tc.code)
			tt := harness(value, tc.props)
			b, _ := tt.Find("One-time code")
			center := func(i int) float32 {
				x := b.X + float32(i*32+16)
				for _, sep := range tc.props.separators() {
					if i >= sep {
						x += 8
					}
				}
				return x
			}
			tt.ClickAt(ui.Point{X: center(len(tc.code) - 1), Y: b.Y + 16})
			for i := len(tc.code) - 1; i >= 0; i-- {
				tt.Key(0, ui.KeyBackspace)
				if got := value.Peek(); got != tc.code[:i] {
					t.Fatalf("got %q, want %q", got, tc.code[:i])
				}
				img := tt.Image()
				scale := float32(img.Bounds().Dx()) / 480
				x := int(center(i) * scale)
				if img.RGBAAt(x, int((b.Y-2)*scale)) == img.RGBAAt(x, int((b.Y-6)*scale)) {
					t.Fatalf("missing focus ring on slot %d", i)
				}
			}
			tt.Type("9")
			if value.Peek() != "9" {
				t.Fatal("cannot type after clearing the code")
			}
		})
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
		tt.ClickAt(ui.Point{X: 240 - 96 + float32(i)*32 + 16, Y: 100})
		tt.Type("1")
		if value.Peek() != "1" {
			t.Errorf("clicking cell %d did not focus the input", i)
		}
	}
}

func TestGroupedCellEditingAndAccessibility(t *testing.T) {
	value := ui.NewSignal("123456")
	tt := harness(value, Props{Separator: 3, Title: "验证码", Invalid: true})
	field, ok := tt.AccessByRole(ui.RoleTextField, "验证码")
	if !ok || !field.Focusable || !field.Invalid || field.Value != "123456" {
		t.Fatalf("unexpected accessibility state: %+v", field)
	}
	tt.ClickAt(ui.Point{X: field.Bounds.X + 3*32 + 8 + 16, Y: field.Bounds.Y + 16})
	tt.Type("9")
	if value.Peek() != "123956" {
		t.Fatalf("editing after separator = %q, want 123956", value.Peek())
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("42")
	if value.Peek() != "42" {
		t.Fatalf("replacing selection = %q, want 42", value.Peek())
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
	tt := harness(ui.NewSignal(""), Props{Length: 6, Separators: []int{2, 9}})
	bounds, ok := tt.Find("One-time code")
	if !ok || bounds.W != 6*32+8 {
		t.Fatalf("out-of-range separator changed field size: %+v", bounds)
	}
}

func TestRTLOrder(t *testing.T) {
	value := ui.NewSignal("")
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Direction(ui.RightToLeft).Children(func() {
			Input(value, Props{Length: 3})
		})
	}, 480, 200)
	b, ok := tt.Find("One-time code")
	if !ok {
		t.Fatal("missing RTL input")
	}
	tt.ClickAt(ui.Point{X: b.X + b.W - 16, Y: b.Y + 16})
	check := func(slot int) {
		t.Helper()
		img := tt.Image()
		scale := float32(img.Bounds().Dx()) / 480
		for i := range 3 {
			x := int((b.X + float32(i*32+16)) * scale)
			ring := img.RGBAAt(x, int((b.Y-2)*scale)) != img.RGBAAt(x, int((b.Y-6)*scale))
			if ring != (i == slot) {
				t.Fatalf("expected RTL focus ring on visual slot %d, slot %d ring=%v", slot, i, ring)
			}
		}
	}
	check(2)
	tt.Type("1")
	check(1)
	tt.Type("23")
	check(0)
	if value.Peek() != "123" {
		t.Fatalf("value = %q, want 123", value.Peek())
	}
	tt.ClickAt(ui.Point{X: b.X + b.W - 16, Y: b.Y + 16})
	tt.Type("9")
	if value.Peek() != "923" {
		t.Fatalf("editing rightmost digit = %q, want 923", value.Peek())
	}
}
