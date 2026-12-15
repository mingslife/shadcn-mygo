package messagescroller

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func harness(count *int) (*ui.Tester, *ui.ScrollState) {
	var s ui.ScrollState
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Padding(16).Children(func() {
			ui.Column(c).Width(300).Height(160).Children(func() {
				Scroller(c, &s, *count, func() {
					ui.Column(c).Gap(8).FillWidth().Padding(8).Children(func() {
						for i := 0; i < *count; i++ {
							ui.Text(c, "Message "+string(rune('A'+i))).FontSize(14)
						}
					})
				})
			})
		})
	}, 400, 260)
	return tt, &s
}

// The feed opens at its foot and keeps it in view as messages arrive.
func TestSticksToFoot(t *testing.T) {
	count := 12
	tt, s := harness(&count)
	tt.Advance(400 * time.Millisecond)
	if s.Y < s.MaxY-1 {
		t.Fatalf("the feed did not open at the foot: Y=%v MaxY=%v", s.Y, s.MaxY)
	}
	count = 16
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	if s.Y < s.MaxY-1 {
		t.Fatalf("growth did not keep the foot: Y=%v MaxY=%v", s.Y, s.MaxY)
	}
}

// Scrolled up, the feed stays put as messages arrive, and the jump button
// brings the foot back.
func TestJumpButton(t *testing.T) {
	count := 12
	tt, s := harness(&count)
	tt.Advance(400 * time.Millisecond)
	s.Y = 0
	tt.Frame()
	if _, ok := tt.Find("Scroll to end"); !ok {
		t.Fatal("the jump button is not shown away from the foot")
	}
	count = 16
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	if s.Y > 1 {
		t.Fatalf("the reader was pulled down: Y=%v", s.Y)
	}
	if err := tt.Click("Scroll to end"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(800 * time.Millisecond)
	if s.Y < s.MaxY-1 {
		t.Fatalf("the jump did not reach the foot: Y=%v MaxY=%v", s.Y, s.MaxY)
	}
	if _, ok := tt.Find("Scroll to end"); ok {
		t.Error("the jump button stayed at the foot")
	}
}
