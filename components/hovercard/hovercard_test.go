package hovercard

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func newHarness(t *testing.T) (*ui.Tester, *bool) {
	t.Helper()
	open := false
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		tk := theme.TokensOf(c)
		ui.Column(c).Fill().Padding(40).Children(func() {
			trigger := ui.Box(c).Size(80, 24).Background(tk.Border).Label("trigger")
			Card(c, trigger, &open, Props{}, func() {
				ui.Text(c, "Creates beauty in code.").FontSize(14)
			})
		})
	}, 400, 300)
	return tt, &open
}

// The card shows while the pointer rests on the trigger, with no press.
func TestHoverOpens(t *testing.T) {
	tt, open := newHarness(t)
	tt.Move(60, 50)
	tt.Frame()
	if !*open {
		t.Fatal("hovering the trigger did not open the card")
	}
	if !tt.HasText("Creates beauty in code.") {
		t.Error("the card's content is not shown")
	}
}

// Leaving the trigger closes the card after the close delay, on its own.
func TestLeaveCloses(t *testing.T) {
	tt, open := newHarness(t)
	tt.Move(60, 50)
	tt.Frame()
	tt.Move(300, 260)
	tt.Frame()
	if !*open {
		t.Fatal("the card went at once rather than after the delay")
	}
	tt.Advance(defaultCloseDelay)
	if *open {
		t.Error("the card stayed once the pointer left it")
	}
	// The card fades out once it closes.
	tt.Advance(2 * fade.Duration)
	if tt.HasText("Creates beauty in code.") {
		t.Error("the card's content is still shown")
	}
}

// Coming back within the delay keeps the card.
func TestReturnKeeps(t *testing.T) {
	tt, open := newHarness(t)
	tt.Move(60, 50)
	tt.Frame()
	tt.Move(300, 260)
	tt.Frame()
	tt.Advance(defaultCloseDelay / 2)
	tt.Move(60, 50)
	tt.Frame()
	tt.Advance(2 * defaultCloseDelay)
	if !*open {
		t.Error("the card closed though the pointer came back")
	}
}

// The card fades in rather than appearing at once: its text is drawn lighter
// on the frame it opens than it rests.
func TestFadesIn(t *testing.T) {
	tt, _ := newHarness(t)
	tt.Move(60, 50)
	tt.Frame()
	// The text sits a step below the trigger, which starts at (40, 40).
	ink := func() uint8 { return tt.Image().RGBAAt(70, 88).R }
	if start := ink(); start < 80 {
		t.Fatalf("the card shows whole at once: R=%d", start)
	}
	tt.Advance(2 * fade.Duration)
	if end := ink(); end > 60 {
		t.Fatalf("the card did not come to rest: R=%d", end)
	}
}
