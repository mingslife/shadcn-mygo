package codeblock

import (
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

const sample = "func main() {\n\tprintln(\"hi\")\n}"

func harness(t *testing.T) *ui.Tester {
	t.Helper()
	return ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			CodeBlock(func() {
				Header("main.go", nil, func() {
					CopyButton(sample)
				})
				Content(sample, ContentProps{
					LineNumbers: true,
					States:      map[int]LineState{1: Added},
				})
				Footer(func() {
					ui.Text("3 lines").Style(s.FontSize(12), s.TextColor(theme.TokensOf().MutedForeground))
				})
			})
		})
	}, 480, 260)
}

// The block draws its title, numbered lines and footer.
func TestDraws(t *testing.T) {
	tt := harness(t)
	for _, want := range []string{"main.go", "func main() {", "1", "2", "3", "3 lines"} {
		if !tt.HasText(want) {
			t.Errorf("%q is not drawn", want)
		}
	}
}

// The copy action puts the code on the clipboard and turns to a check for
// two seconds.
func TestCopy(t *testing.T) {
	tt := harness(t)
	if err := tt.Click("Copy"); err != nil {
		t.Fatal(err)
	}
	if got := tt.Clipboard(); got != sample {
		t.Fatalf("clipboard=%q, want the code", got)
	}
	if _, ok := tt.Find("Copied"); !ok {
		t.Fatal("the check state is not shown after the copy")
	}
	tt.MoveTo(ui.Point{X: 470, Y: 250})
	tt.Advance(2100 * time.Millisecond)
	tt.Frame()
	if _, ok := tt.Find("Copy"); !ok {
		t.Fatal("the copy state did not come back after two seconds")
	}
}

// A long unwrapped line scrolls sideways instead of ellipsizing.
func TestLongLineScrolls(t *testing.T) {
	long := strings.Repeat("word ", 60)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			CodeBlock(func() {
				Content(long, ContentProps{})
			})
		})
	}, 400, 200)
	before := tt.Image()
	tt.Scroll(ui.Point{X: 200, Y: 40}, 120, 0)
	tt.Frame()
	after := tt.Image()
	changed := 0
	b := before.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y += 2 {
		for x := b.Min.X; x < b.Max.X; x += 2 {
			r1, g1, b1, _ := before.At(x, y).RGBA()
			r2, g2, b2, _ := after.At(x, y).RGBA()
			if r1 != r2 || g1 != g2 || b1 != b2 {
				changed++
			}
		}
	}
	if changed == 0 {
		t.Fatal("the long line did not scroll sideways")
	}
}

// A double-click selects a word of the code, and Cmd+C copies it without
// the line numbers.
func TestSelectAndCopy(t *testing.T) {
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			CodeBlock(func() {
				Content(sample, ContentProps{LineNumbers: true})
			})
		})
	}, 480, 260)
	r, ok := tt.Find("func main() {")
	if !ok {
		t.Fatal("no code text")
	}
	// Second line: println("hi").
	r.Y += 20
	pt := ui.Point{X: r.X + 4, Y: r.Y + r.H/2}
	tt.PressButton(pt, 0, 2)
	tt.ReleaseButton(pt, 0)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyC)
	tt.Frame()
	got := tt.Clipboard()
	if got == "" || strings.Contains(got, "2") {
		t.Fatalf("clipboard=%q, want a selection without the line number", got)
	}
}
