package scrollarea

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestScrollAxes(t *testing.T) {
	for _, horizontal := range []bool{false, true} {
		t.Run(map[bool]string{false: "vertical", true: "horizontal"}[horizontal], func(t *testing.T) {
			var state ui.ScrollState
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Apply(c)
				ScrollArea(c, Props{Width: 100, Height: 100, Horizontal: horizontal}, func() {
					ui.Box(c).Size(400, 400).Shrink(0)
				}).TrackScroll(&state)
			}, 200, 200)
			tt.Scroll(50, 50, 40, 50)
			if horizontal && (state.X <= 0 || state.Y != 0 || state.MaxX <= 0) {
				t.Fatalf("horizontal area moved on wrong axis: %+v", state)
			}
			if !horizontal && (state.Y <= 0 || state.X != 0 || state.MaxY <= 0) {
				t.Fatalf("vertical area moved on wrong axis: %+v", state)
			}
		})
	}
}

func TestRTLVerticalScrollbarIsOnLeft(t *testing.T) {
	var state ui.ScrollState
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Width(100).Direction(ui.RightToLeft).Children(func() {
			ScrollArea(c, Props{Width: 100, Height: 100}, func() {
				ui.Box(c).Size(100, 400)
			}).TrackScroll(&state).KeepScrollbars(true).ScrollbarStyle(ui.ScrollbarStyle{
				TrackWidth: 12, ThumbWidth: 6, Track: ui.RGB(240, 20, 30),
			})
		})
	}, 200, 200)
	img := tt.Image()
	if img.RGBAAt(5, 50).G != 20 || img.RGBAAt(95, 50).G == 20 {
		t.Fatal("RTL vertical scrollbar track should be on the left")
	}
	tt.Scroll(50, 50, 0, 40)
	if state.Y <= 0 {
		t.Fatalf("RTL area did not scroll: %+v", state)
	}
}

func TestKeyboardAndScrollbarDrag(t *testing.T) {
	var state ui.ScrollState
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ScrollArea(c, Props{Width: 100, Height: 100}, func() {
			ui.Box(c).Size(100, 400)
		}).TrackScroll(&state).KeepScrollbars(true).Label("Scroll area")
	}, 200, 200)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Scroll area") {
		t.Fatal("scroll area cannot be focused with Tab")
	}
	tt.Key(0, ui.KeyDown)
	if state.Y <= 0 {
		t.Fatal("focused area did not scroll with Down")
	}
	state.Y = 0
	tt.Frame()
	tt.Press(95, 10)
	tt.Move(95, 50)
	tt.Release(95, 50)
	if state.Y <= 0 {
		t.Fatal("dragging the scrollbar did not scroll")
	}
}
