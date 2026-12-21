package hovercard

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func newHarness(t *testing.T) (*ui.Tester, *ui.Signal[bool]) {
	t.Helper()
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(40)).Children(func() {
			trigger := ui.Box().Style(
				s.Width(80), s.Height(24),
				s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })),
			).Label("trigger")
			Card(trigger, open, Props{}, func() {
				ui.Text("Creates beauty in code.").Style(s.FontSize(14))
			})
		})
	}, 400, 300)
	return tt, open
}

func TestHoverOpens(t *testing.T) {
	tt, open := newHarness(t)
	tt.MoveTo(ui.Point{X: 60, Y: 50})
	tt.Frame()
	if !open.Get() {
		t.Fatal("hovering the trigger did not open the card")
	}
	if !tt.HasText("Creates beauty in code.") {
		t.Error("the card's content is not shown")
	}
}

func TestLeaveCloses(t *testing.T) {
	tt, open := newHarness(t)
	tt.MoveTo(ui.Point{X: 60, Y: 50})
	tt.Frame()
	tt.MoveTo(ui.Point{X: 300, Y: 260})
	tt.Frame()
	if !open.Get() {
		t.Fatal("the card went at once rather than after the delay")
	}
	tt.Advance(defaultCloseDelay)
	if open.Get() {
		t.Error("the card stayed once the pointer left it")
	}
	tt.Advance(2 * 150 * time.Millisecond)
	if tt.HasText("Creates beauty in code.") {
		t.Error("the card's content is still shown")
	}
}

func TestReturnKeeps(t *testing.T) {
	tt, open := newHarness(t)
	tt.MoveTo(ui.Point{X: 60, Y: 50})
	tt.Frame()
	tt.MoveTo(ui.Point{X: 300, Y: 260})
	tt.Frame()
	tt.Advance(defaultCloseDelay / 2)
	tt.MoveTo(ui.Point{X: 60, Y: 50})
	tt.Frame()
	tt.Advance(2 * defaultCloseDelay)
	if !open.Get() {
		t.Error("the card closed though the pointer came back")
	}
}

func TestFadesIn(t *testing.T) {
	tt, _ := newHarness(t)
	tt.MoveTo(ui.Point{X: 60, Y: 50})
	tt.Frame()
	r, ok := tt.Find("Creates beauty in code.")
	if !ok {
		t.Fatal("the card's content is not shown")
	}
	ink := func() uint8 {
		img := tt.Image()
		minR := uint8(255)
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			for x := int(r.X); x < int(r.X+r.W); x++ {
				if v := img.RGBAAt(x, y).R; v < minR {
					minR = v
				}
			}
		}
		return minR
	}
	if start := ink(); start < 80 {
		t.Fatalf("the card shows whole at once: R=%d", start)
	}
	tt.Advance(2 * 150 * time.Millisecond)
	if end := ink(); end > 60 {
		t.Fatalf("the card did not come to rest: R=%d", end)
	}
}
