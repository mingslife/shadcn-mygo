package toast

import (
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
			bounds := toastStatusBounds(t, h.tt, 2)
			if bounds[0].H != before.H {
				t.Fatalf("existing toast changed size: before=%+v now=%+v", before, bounds[0])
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

func TestToastOpensAndCloses(t *testing.T) {
	h := newHarness(600)
	closed := 0
	h.add(ui.Toast{ID: "one", Title: "Saved", Timeout: -1, OnClose: func() { closed++ }})
	h.tt.Advance(time.Second)
	if !h.tt.HasText("Saved") {
		t.Fatal("toast did not show")
	}
	h.queue(func() { ui.Current().CloseToast("one") })
	h.tt.Advance(time.Second)
	if h.tt.HasText("Saved") || closed != 1 {
		t.Fatalf("close did not finish correctly: closed=%d texts=%q", closed, h.tt.Texts())
	}
}

func TestToastReducedMotion(t *testing.T) {
	h := newHarness(600, ui.TesterOptions{ReduceMotion: true})
	h.queue(func() { ui.Current().AddToast(ui.Toast{ID: "one", Title: "Saved", Timeout: -1}) })
	if !h.tt.HasText("Saved") {
		t.Fatal("toast did not show with reduced motion")
	}
	h.queue(func() { ui.Current().CloseToast("one") })
	h.tt.Frame()
	if h.tt.HasText("Saved") {
		t.Fatal("toast remained visible after reduced-motion close")
	}
}

func TestStackPeeksAndExpandsSmoothly(t *testing.T) {
	h := newHarness(600)
	for _, title := range []string{"First", "Second", "Third"} {
		h.add(ui.Toast{Title: title, Timeout: -1})
	}
	h.tt.Advance(time.Second)
	bounds := toastStatusBounds(t, h.tt, 3)
	for i := 0; i < 2; i++ {
		if bounds[i+1].Y-bounds[i].Y != 12 || bounds[i].W >= bounds[i+1].W {
			t.Fatalf("expected scaled stack with 12px peeks: %+v", bounds)
		}
	}
	h.tt.MoveTo(bounds[2].Center())
	h.tt.Advance(80 * time.Millisecond)
	mid := toastStatusBounds(t, h.tt, 3)
	h.tt.Advance(time.Second)
	open := toastStatusBounds(t, h.tt, 3)
	if mid[0].Y >= bounds[0].Y || mid[0].Y <= open[0].Y {
		t.Fatalf("missing transition: %v -> %v -> %v", bounds, mid, open)
	}
	for i := 0; i < 2; i++ {
		if open[i].Y+open[i].H+12 != open[i+1].Y || open[i].W != open[2].W {
			t.Fatalf("expanded stack: %+v", open)
		}
	}
	h.tt.MoveTo(ui.Point{X: open[0].Center().X, Y: open[1].Y - 6})
	h.tt.Advance(time.Second)
	if toastStatusBounds(t, h.tt, 3)[0] != open[0] {
		t.Fatal("moving through the gap collapsed the stack")
	}
	h.tt.MoveTo(ui.Point{X: 1, Y: 1})
	h.tt.Advance(time.Second)
	if toastStatusBounds(t, h.tt, 3)[0] != bounds[0] {
		t.Fatal("stack did not collapse after pointer left")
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
	h.tt.MoveTo(ui.Point{X: front.X + front.W/2, Y: front.Y + front.H/2})
	h.tt.Advance(time.Second)
	if err := h.tt.Click("Undo First"); err != nil {
		t.Fatal(err)
	}
	h.tt.Advance(time.Second)
	if called != "First" || h.tt.HasText("First") || !h.tt.HasText("Second") {
		t.Fatalf("action targeted wrong toast: called %q, texts %q", called, h.tt.Texts())
	}
}

func TestCloseToastButton(t *testing.T) {
	h := newHarness(600)
	h.add(ui.Toast{Title: "Saved", Timeout: -1})
	h.tt.Advance(time.Second)
	if err := h.tt.Click("Close toast"); err != nil {
		t.Fatal(err)
	}
	h.tt.Advance(time.Second)
	if h.tt.HasText("Saved") {
		t.Fatal("close button did not dismiss the toast")
	}
}
