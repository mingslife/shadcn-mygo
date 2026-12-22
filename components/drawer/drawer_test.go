package drawer

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func bounds(t *testing.T, tt *ui.Tester, name string) ui.Rect {
	t.Helper()
	panel, ok := tt.AccessByRole(ui.RoleDialog, name)
	if !ok {
		t.Fatalf("drawer %q is missing", name)
	}
	return panel.Bounds
}

func settle(tt *ui.Tester) { tt.Advance(600 * time.Millisecond) }

func TestEdgesAndSwipe(t *testing.T) {
	for _, side := range []SwipeDirection{Down, Up, Left, Right} {
		t.Run(fmt.Sprint(side), func(t *testing.T) {
			open := ui.NewSignal(true)
			tt := ui.NewTester(func() {
				theme.Apply()
				Drawer(open, Props{
					Title: "Drawer", SwipeDirection: side, Width: 240, Height: 240, ShowSwipeHandle: true,
				}, func() { Header("Drawer", "Drag to dismiss") })
			}, 600, 500)
			settle(tt)
			p := bounds(t, tt, "Drawer")
			x, y := p.X+p.W/2, p.Y+p.H/2
			var edge float32
			switch side {
			case Down:
				edge, y = 500-p.Y-p.H, p.Y+6
			case Up:
				edge, y = p.Y, p.Y+p.H-6
			case Left:
				edge, x = p.X, p.X+p.W-6
			case Right:
				edge, x = 600-p.X-p.W, p.X+6
			}
			if abs(edge-8) > .5 {
				t.Fatalf("drawer is not docked at the requested edge: %v", p)
			}
			dx, dy := along(side, -120)
			tt.PressButton(ui.Point{X: x, Y: y}, 0, 1)
			tt.MoveTo(ui.Point{X: x + dx, Y: y + dy})
			moved := bounds(t, tt, "Drawer")
			if moved == p {
				t.Fatal("drawer did not move with the pointer")
			}
			tt.ReleaseButton(ui.Point{X: x + dx, Y: y + dy}, 0)
			if open.Peek() {
				t.Fatal("swipe did not dismiss drawer")
			}
			if released := bounds(t, tt, "Drawer"); released == p {
				t.Fatal("drawer jumped back to its original position on release")
			}
			settle(tt)
			if _, ok := tt.AccessByRole(ui.RoleDialog, "Drawer"); ok {
				t.Fatal("closed drawer still exposed")
			}
		})
	}
}

func TestModalAndNonModalOutsidePress(t *testing.T) {
	for _, tc := range []struct {
		name                string
		nonmodal, keep, end bool
		clicks              int
	}{
		{"modal", false, false, false, 0},
		{"nonmodal", true, false, false, 1},
		{"persistent nonmodal", true, true, true, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open, clicks := ui.NewSignal(true), 0
			tt := ui.NewTester(func() {
				theme.Apply()
				// TODO(mygo 1.0): this handler changes clicks, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				ui.Button("Behind").OnClick(func() {
					clicks++
				})
				Drawer(open, Props{
					Title: "Front", Height: 200, NonModal: tc.nonmodal, DisablePointerDismissal: tc.keep,
				}, func() { Header("Front", "") })
			}, 600, 500)
			settle(tt)
			tt.ClickAt(ui.Point{X: 20, Y: 12})
			if open.Peek() != tc.end || clicks != tc.clicks {
				t.Fatalf("outside click: open %v, background clicks %d", open.Peek(), clicks)
			}
			if open.Peek() {
				tt.Key(0, ui.KeyEscape)
				if open.Peek() {
					t.Fatal("Escape did not dismiss non-modal drawer")
				}
			}
		})
	}
}

func TestContentSizedDrawer(t *testing.T) {
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		theme.Apply()
		Drawer(open, Props{Title: "Auto", Inset: 12, MaxHeight: 180}, func() {
			ui.Box().Style(s.Height(400), s.NoShrink(true))
		})
	}, 600, 500)
	settle(tt)
	p := bounds(t, tt, "Auto")
	if abs(p.X-12) > .5 || abs(p.H-180) > .5 || abs(500-p.Y-p.H-12) > .5 {
		t.Fatalf("custom size or inset not respected: %v", p)
	}
}

func TestSnapPoints(t *testing.T) {
	open := ui.NewSignal(true)
	active := ui.NewSignal(float32(.4))
	var changed []float32
	tt := ui.NewTester(func() {
		theme.Apply()
		Drawer(open, Props{
			Title: "Snap", ShowSwipeHandle: true, SnapPoints: []float32{1, .4}, SnapPoint: active,
			OnSnapPointChange: func(p float32) { changed = append(changed, p) },
		}, func() { Header("Snap", "") })
	}, 600, 500)
	settle(tt)
	p := bounds(t, tt, "Snap")
	if abs(p.H-200) > 1 {
		t.Fatalf("unexpected compact height: %v", p)
	}
	tt.PressButton(ui.Point{X: 300, Y: p.Y + 6}, 0, 1)
	tt.MoveTo(ui.Point{X: 300, Y: p.Y - 140})
	tt.ReleaseButton(ui.Point{X: 300, Y: p.Y - 140}, 0)
	settle(tt)
	p = bounds(t, tt, "Snap")
	if !open.Peek() || active.Peek() != 1 || abs(p.H-484) > 1 {
		t.Fatalf("did not expand: open %v, point %v, bounds %v", open.Peek(), active.Peek(), p)
	}
	tt.PressButton(ui.Point{X: 300, Y: p.Y + 6}, 0, 1)
	tt.MoveTo(ui.Point{X: 300, Y: p.Y + 195})
	tt.ReleaseButton(ui.Point{X: 300, Y: p.Y + 195}, 0)
	settle(tt)
	if !open.Peek() || active.Peek() != .4 || len(changed) != 2 || changed[0] != 1 || changed[1] != .4 {
		t.Fatalf("did not collapse: open %v, point %v, callbacks %v", open.Peek(), active.Peek(), changed)
	}
}
