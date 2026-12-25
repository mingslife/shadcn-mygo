package scrollarea

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestScrollAxes(t *testing.T) {
	for _, horizontal := range []bool{false, true} {
		t.Run(map[bool]string{false: "vertical", true: "horizontal"}[horizontal], func(t *testing.T) {
			state := ui.NewScrollState()
			tt := ui.NewTester(func() {
				theme.Apply()
				ScrollArea(Props{Width: 100, Height: 100, Horizontal: horizontal}, func() {
					ui.Box().Style(s.Width(400), s.Height(400), s.NoShrink(true))
				}).TrackScroll(state)
			}, 200, 200)
			tt.Scroll(ui.Point{X: 50, Y: 50}, 50, 50)
			tt.Frame()
			if horizontal && (state.X() <= 0 || state.Y() != 0 || state.MaxX() <= 0) {
				t.Fatalf("horizontal area moved on wrong axis: x=%v y=%v maxX=%v", state.X(), state.Y(), state.MaxX())
			}
			if !horizontal && (state.Y() <= 0 || state.X() != 0 || state.MaxY() <= 0) {
				t.Fatalf("vertical area moved on wrong axis: x=%v y=%v maxY=%v", state.X(), state.Y(), state.MaxY())
			}
		})
	}
}

func TestRTLVerticalScroll(t *testing.T) {
	state := ui.NewScrollState()
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(100)).Direction(ui.RightToLeft).Children(func() {
			ScrollArea(Props{Width: 100, Height: 100}, func() {
				ui.Box().Style(s.Width(100), s.Height(400))
			}).TrackScroll(state)
		})
	}, 200, 200)
	tt.Scroll(ui.Point{X: 50, Y: 50}, 0, 40)
	tt.Frame()
	if state.Y() <= 0 {
		t.Fatalf("RTL area did not scroll: y=%v", state.Y())
	}
}

func TestKeyboardScroll(t *testing.T) {
	state := ui.NewScrollState()
	tt := ui.NewTester(func() {
		theme.Apply()
		ScrollArea(Props{Width: 100, Height: 100}, func() {
			ui.Box().Style(s.Width(100), s.Height(400))
		}).TrackScroll(state).Label("Scroll area")
	}, 200, 200)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Scroll area") {
		t.Fatal("scroll area cannot be focused with Tab")
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if state.Y() <= 0 {
		t.Fatalf("focused area did not scroll with Down: y=%v", state.Y())
	}
}
