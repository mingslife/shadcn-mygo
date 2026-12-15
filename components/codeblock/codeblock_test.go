package codeblock

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

const sample = "func main() {\n\tprintln(\"hi\")\n}"

func harness(t *testing.T) *ui.Tester {
	t.Helper()
	return ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Padding(16).Children(func() {
			CodeBlock(c, func() {
				Header(c, "main.go", func() {
					CopyButton(c, sample)
				})
				Content(c, sample, ContentProps{
					LineNumbers: true,
					States:      map[int]LineState{1: Added},
				})
				Footer(c, func() {
					ui.Text(c, "3 lines").FontSize(12).
						TextColor(theme.TokensOf(c).MutedForeground)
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
	// The actions show on hover: move over the header first.
	h, ok := tt.Find("main.go")
	if !ok {
		t.Fatal("no header")
	}
	tt.Move(h.X+10, h.Y+h.H/2)
	tt.Frame()
	if err := tt.Click("Copy"); err != nil {
		t.Fatal(err)
	}
	if got := tt.Clipboard(); got != sample {
		t.Fatalf("clipboard=%q, want the code", got)
	}
	if _, ok := tt.Find("Copied"); !ok {
		t.Fatal("the check state is not shown after the copy")
	}
	tt.Move(470, 250)
	tt.Advance(2100 * time.Millisecond)
	h, _ = tt.Find("main.go")
	tt.Move(h.X+10, h.Y+h.H/2)
	tt.Frame()
	if _, ok := tt.Find("Copy"); !ok {
		t.Fatal("the copy state did not come back after two seconds")
	}
}
