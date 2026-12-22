package toast

import (
	"bytes"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestNewToastDoesNotJumpExistingStack(t *testing.T) {
	for _, description := range []string{"", "A longer description that wraps across multiple lines in the notification, changing its height substantially."} {
		t.Run(description, func(t *testing.T) {
			h := newHarness(400)
			h.add(ui.Toast{ID: "one", Title: "First", Timeout: -1})
			h.tt.Advance(time.Second)
			before := toastStatusBounds(t, h.tt, 1)[0]
			h.add(ui.Toast{ID: "two", Title: "Second", Description: description, Timeout: -1})
			for i := 0; i < 60; i++ {
				bounds := toastStatusBounds(t, h.tt, 2)
				bottom := bounds[0].Y + bounds[0].H
				if math.Abs(float64(bottom-(before.Y+before.H))) > 25 {
					t.Fatalf("existing toast jumped after %d frames: before=%+v now=%+v", i, before, bounds)
				}
				h.tt.Advance(16 * time.Millisecond)
			}
		})
	}
}

func toastStatusBounds(t *testing.T, tt *ui.Tester, want int) []ui.Rect {
	t.Helper()
	var bounds []ui.Rect
	for _, info := range tt.AccessAll() {
		if info.Role == ui.RoleStatus {
			bounds = append(bounds, info.Bounds)
		}
	}
	if len(bounds) != want {
		t.Fatalf("got %d toast status elements, want %d: %+v", len(bounds), want, tt.AccessAll())
	}
	return bounds
}

func TestToastSlidesInAndOut(t *testing.T) {
	h := newHarness(600)
	closed := 0
	h.add(ui.Toast{ID: "one", Title: "Saved", Timeout: -1, OnClose: func() { closed++ }})
	first := append([]byte(nil), h.tt.Image().Pix...)
	h.tt.Advance(100 * time.Millisecond)
	middle := append([]byte(nil), h.tt.Image().Pix...)
	h.tt.Advance(time.Second)
	settled := append([]byte(nil), h.tt.Image().Pix...)
	if bytes.Equal(first, middle) || bytes.Equal(middle, settled) {
		t.Fatal("entry did not animate through intermediate frames")
	}

	h.pending = func(c *ui.Context) { c.CloseToast("one") }
	h.tt.Frame()
	closing := append([]byte(nil), h.tt.Image().Pix...)
	h.tt.Advance(100 * time.Millisecond)
	middle = append([]byte(nil), h.tt.Image().Pix...)
	h.tt.Advance(time.Second)
	if bytes.Equal(closing, middle) || h.tt.HasText("Saved") || closed != 1 {
		t.Fatalf("exit did not animate and finish correctly: closed=%d texts=%q", closed, h.tt.Texts())
	}
}

func TestToastReducedMotion(t *testing.T) {
	h := newHarness(600)
	h.tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	h.add(ui.Toast{ID: "one", Title: "Saved", Timeout: -1})
	first := append([]byte(nil), h.tt.Image().Pix...)
	h.tt.Advance(time.Second)
	if !bytes.Equal(first, h.tt.Image().Pix) {
		t.Fatal("entry moved with reduced motion enabled")
	}
	h.pending = func(c *ui.Context) { c.CloseToast("one") }
	h.tt.Frame()
	if h.tt.HasText("Saved") {
		t.Fatal("toast remained visible after reduced-motion close")
	}
}

func TestStackExpandsOnHoverAndCollapses(t *testing.T) {
	h := newHarness(600)
	for _, title := range []string{"First", "Second", "Third"} {
		h.add(ui.Toast{Title: title, Timeout: -1})
	}
	h.tt.Advance(time.Second)
	closed := toastStatusBounds(t, h.tt, 3)
	if closed[0].Y+closed[0].H <= closed[1].Y || closed[1].Y+closed[1].H <= closed[2].Y {
		t.Fatalf("toasts should overlap when collapsed: %+v", closed)
	}

	front := closed[2]
	h.tt.Move(front.X+front.W/2, front.Y+front.H/2)
	h.tt.Advance(time.Second)
	opened := toastStatusBounds(t, h.tt, 3)
	if opened[0].Y+opened[0].H > opened[1].Y || opened[1].Y+opened[1].H > opened[2].Y {
		t.Fatalf("hovered toasts should expand without overlap: %+v", opened)
	}

	h.tt.Move(1, 1)
	h.tt.Advance(time.Second)
	closedAgain := toastStatusBounds(t, h.tt, 3)
	if closedAgain[0].Y+closedAgain[0].H <= closedAgain[1].Y ||
		closedAgain[1].Y+closedAgain[1].H <= closedAgain[2].Y {
		t.Fatalf("toasts should collapse when pointer leaves: %+v", closedAgain)
	}
}

func TestStackExpandsOnKeyboardFocus(t *testing.T) {
	h := newHarness(600)
	for _, title := range []string{"First", "Second"} {
		h.add(ui.Toast{Title: title, Timeout: -1})
	}
	h.tt.Advance(time.Second)
	h.tt.Key(0, ui.KeyTab)
	h.tt.Advance(time.Second)
	bounds := toastStatusBounds(t, h.tt, 2)
	if bounds[0].Y+bounds[0].H > bounds[1].Y {
		t.Fatalf("focused toasts should expand: %+v", bounds)
	}
}

func TestExpandedStackKeepsActionsWorking(t *testing.T) {
	h := newHarness(600)
	var called string
	for _, title := range []string{"First", "Second"} {
		title := title
		h.add(ui.Toast{
			Title: title, Action: "Undo " + title, Timeout: -1,
			OnAction: func() { called = title },
		})
	}
	h.tt.Advance(time.Second)
	front := toastStatusBounds(t, h.tt, 2)[1]
	h.tt.Move(front.X+front.W/2, front.Y+front.H/2)
	h.tt.Advance(time.Second)
	if err := h.tt.Click("Undo First"); err != nil {
		t.Fatal(err)
	}
	h.tt.Advance(time.Second)
	if called != "First" || h.tt.HasText("First") || !h.tt.HasText("Second") {
		t.Fatalf("action targeted wrong toast: called %q, texts %q", called, h.tt.Texts())
	}
}

func TestSwipeDismissAndShortDragCancel(t *testing.T) {
	h := newHarness(600)
	h.add(ui.Toast{Title: "Saved", Timeout: -1})
	h.tt.Advance(time.Second)
	b := toastStatusBounds(t, h.tt, 1)[0]
	x, y := b.X+24, b.Y+b.H/2
	h.tt.Press(x, y)
	h.tt.Move(x+20, y)
	h.tt.Release(x+20, y)
	h.tt.Advance(time.Second)
	if !h.tt.HasText("Saved") {
		t.Fatal("short drag dismissed the toast")
	}
	b = toastStatusBounds(t, h.tt, 1)[0]
	x, y = b.X+24, b.Y+b.H/2
	h.tt.Press(x, y)
	h.tt.Move(x+150, y)
	h.tt.Release(x+150, y)
	h.tt.Advance(time.Second)
	if h.tt.HasText("Saved") {
		t.Fatal("long swipe did not dismiss the toast")
	}
}
