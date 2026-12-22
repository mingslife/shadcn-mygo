package toast

import (
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

type harness struct {
	pending func()
	tt      *ui.Tester
	tick    *ui.Signal[int]
}

func newHarness(w float32, opts ...ui.TesterOptions) *harness {
	h := &harness{tick: ui.NewSignal(0)}
	view := func() {
		theme.Apply()
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(theme.TokensOf().Background))
		ui.Effect(func() {
			_ = h.tick.Get()
			if h.pending != nil {
				fn := h.pending
				h.pending = nil
				fn()
			}
		})
		Host()
	}
	if len(opts) > 0 {
		h.tt = ui.NewTesterWith(view, w, 400, opts[0])
	} else {
		h.tt = ui.NewTester(view, w, 400)
	}
	return h
}

func (h *harness) queue(fn func()) {
	h.pending = fn
	h.tick.Set(h.tick.Peek() + 1)
	h.tt.Frame()
}

func (h *harness) add(toast ui.Toast) {
	h.queue(func() { ui.Current().AddToast(toast) })
}

func status(t *testing.T, h *harness) ui.Rect {
	t.Helper()
	a, ok := h.tt.AccessByRole(ui.RoleStatus, "")
	if !ok {
		t.Fatalf("no status in accessibility tree: %+v", h.tt.AccessAll())
	}
	return a.Bounds
}

func TestShowAndTypes(t *testing.T) {
	for _, kind := range []string{"", "default", "success", "info", "warning", "error", "loading", "unknown"} {
		t.Run(kind, func(t *testing.T) {
			h := newHarness(600)
			h.add(ui.Toast{Title: "Saved", Description: "All done", Type: kind, Timeout: -1})
			h.tt.Advance(time.Second)
			if !h.tt.HasText("Saved") || !h.tt.HasText("All done") {
				t.Fatalf("missing content: %q", h.tt.Texts())
			}
			b := status(t, h)
			if b.W != 384 || b.X != 200 || b.Y+b.H != 384 {
				t.Errorf("desktop toast bounds = %+v", b)
			}
			if a, ok := h.tt.AccessByRole(ui.RoleButton, "Close toast"); !ok || !a.Focusable {
				t.Errorf("close button not accessible: %+v %v", a, ok)
			}
		})
	}
	h := newHarness(400)
	h.queue(func() { Show("Title", "Description") })
	if !h.tt.HasText("Title") || !h.tt.HasText("Description") {
		t.Errorf("Show lost content: %q", h.tt.Texts())
	}
}

func TestActionsCloseAndKeyboard(t *testing.T) {
	h := newHarness(500)
	actions, closed := 0, 0
	add := func() {
		h.add(ui.Toast{Title: "Deleted", Action: "Undo", Timeout: -1,
			OnAction: func() { actions++ }, OnClose: func() { closed++ }})
		h.tt.Advance(time.Second)
	}
	add()
	if a, ok := h.tt.AccessByRole(ui.RoleButton, "Undo"); !ok || !a.Focusable {
		t.Fatalf("action not accessible: %+v %v", a, ok)
	}
	if err := h.tt.Click("Undo"); err != nil {
		t.Fatal(err)
	}
	if actions != 1 || closed != 1 || h.tt.HasText("Deleted") {
		t.Fatalf("action=%d closed=%d texts=%q", actions, closed, h.tt.Texts())
	}
	add()
	if err := h.tt.Click("Close toast"); err != nil {
		t.Fatal(err)
	}
	if actions != 1 || closed != 2 || h.tt.HasText("Deleted") {
		t.Fatalf("close: action=%d closed=%d texts=%q", actions, closed, h.tt.Texts())
	}
	add()
	for range 6 {
		if h.tt.Focused("Undo") || h.tt.Focused("Close toast") {
			break
		}
		h.tt.Key(0, ui.KeyTab)
	}
	if !h.tt.Focused("Undo") && !h.tt.Focused("Close toast") {
		t.Fatal("Tab cannot reach toast controls")
	}
	h.tt.Key(0, ui.KeyEscape)
	if h.tt.HasText("Deleted") || closed != 3 {
		t.Fatalf("Escape: closed=%d texts=%q", closed, h.tt.Texts())
	}
}

func TestKeyboardActionAndAnnouncements(t *testing.T) {
	h := newHarness(500)
	h.tt.UseScreenReader()
	actions := 0
	h.add(ui.Toast{Title: "Deleted", Description: "File removed", Action: "Undo", Timeout: -1,
		OnAction: func() { actions++ }})
	announcements := h.tt.Announcements()
	if len(announcements) == 0 {
		t.Errorf("missing screen reader announcements")
	}
	joined := ""
	for _, a := range announcements {
		joined += a + " "
	}
	if !strings.Contains(joined, "Deleted") || !strings.Contains(joined, "File removed") {
		t.Errorf("missing screen reader announcements: %q", announcements)
	}
	for range 6 {
		if h.tt.Focused("Undo") {
			break
		}
		h.tt.Key(0, ui.KeyTab)
	}
	if !h.tt.Focused("Undo") {
		t.Fatal("Tab cannot reach action")
	}
	h.tt.Key(0, ui.KeyEnter)
	if actions != 1 || h.tt.HasText("Deleted") {
		t.Errorf("Enter: action=%d texts=%q", actions, h.tt.Texts())
	}
}

func TestTypeIcons(t *testing.T) {
	for _, kind := range []string{"default", "success", "info", "warning", "error", "loading"} {
		h := newHarness(500)
		h.add(ui.Toast{Title: "Message", Type: kind, Timeout: -1})
		h.tt.Advance(time.Second)
		if !h.tt.HasText("Message") {
			t.Errorf("%s: message not shown", kind)
		}
	}
}

func TestUpdateAndTimeout(t *testing.T) {
	h := newHarness(500)
	h.add(ui.Toast{ID: "upload", Title: "Uploading", Type: "loading", Timeout: -1})
	h.tt.Advance(time.Minute)
	if !h.tt.HasText("Uploading") {
		t.Fatal("persistent toast expired")
	}
	h.add(ui.Toast{ID: "upload", Title: "Uploaded", Type: "success", Timeout: time.Second})
	if h.tt.HasText("Uploading") || !h.tt.HasText("Uploaded") {
		t.Fatalf("update did not replace toast: %q", h.tt.Texts())
	}
	h.tt.Advance(500 * time.Millisecond)
	if !h.tt.HasText("Uploaded") {
		t.Fatal("updated toast expired too early")
	}
	h.tt.Advance(time.Second)
	if h.tt.HasText("Uploaded") {
		t.Fatal("updated toast did not expire")
	}
}

func TestActionCanUpdateSameToast(t *testing.T) {
	h := newHarness(500)
	h.queue(func() {
		c := ui.Current()
		c.AddToast(ui.Toast{ID: "retry", Title: "Failed", Action: "Retry", Timeout: -1,
			OnAction: func() {
				c.AddToast(ui.Toast{ID: "retry", Title: "Retrying", Type: "loading", Timeout: -1})
			}})
	})
	h.tt.Advance(time.Second)
	if err := h.tt.Click("Retry"); err != nil {
		t.Fatal(err)
	}
	if h.tt.HasText("Failed") || !h.tt.HasText("Retrying") {
		t.Errorf("action update was closed: %q", h.tt.Texts())
	}
}

func TestVisibleToastLimit(t *testing.T) {
	h := newHarness(500)
	for _, title := range []string{"One", "Two", "Three", "Four"} {
		h.add(ui.Toast{Title: title, Timeout: -1})
	}
	if h.tt.HasText("One") || !h.tt.HasText("Two") || !h.tt.HasText("Three") || !h.tt.HasText("Four") {
		t.Errorf("visible toasts: %q", h.tt.Texts())
	}
}

func TestHoverAndFocusPause(t *testing.T) {
	for _, focus := range []bool{false, true} {
		t.Run(map[bool]string{false: "hover", true: "focus"}[focus], func(t *testing.T) {
			h := newHarness(500)
			h.add(ui.Toast{Title: "Saved", Timeout: time.Second})
			h.tt.Advance(600 * time.Millisecond)
			if focus {
				h.tt.Key(0, ui.KeyTab)
				if !h.tt.Focused("Close toast") {
					t.Fatal("close button not focused")
				}
			} else {
				b := status(t, h)
				h.tt.MoveTo(ui.Point{X: b.X + 5, Y: b.Y + 5})
			}
			h.tt.Advance(2 * time.Second)
			if !h.tt.HasText("Saved") {
				t.Fatal("toast expired while held")
			}
			if focus {
				h.tt.SetFocused(false)
			} else {
				h.tt.MoveTo(ui.Point{X: 1, Y: 1})
			}
			h.tt.Advance(2 * time.Second)
			if h.tt.HasText("Saved") {
				t.Fatal("toast did not expire after release")
			}
		})
	}
}

func TestNarrowAndDark(t *testing.T) {
	h := newHarness(260)
	h.add(ui.Toast{Title: "Saved", Description: "A longer description that should wrap inside the available space.", Type: "success", Action: "Undo", Timeout: -1})
	h.tt.Advance(time.Second)
	b := status(t, h)
	if b.X != 16 || b.W != 228 || b.X+b.W != 244 {
		t.Errorf("narrow toast bounds = %+v", b)
	}
	for _, name := range []string{"Undo", "Close toast"} {
		a, ok := h.tt.AccessByRole(ui.RoleButton, name)
		if !ok || a.Bounds.X < b.X || a.Bounds.X+a.Bounds.W > b.X+b.W {
			t.Errorf("%s outside toast: %+v, toast %+v", name, a.Bounds, b)
		}
	}
	h.tt.SetDark(true)
	h.tt.Advance(time.Second)
	b = status(t, h)
	img := h.tt.Image()
	scale := float32(img.Bounds().Dx()) / 260
	px := img.RGBAAt(int((b.X+8)*scale), int((b.Y+b.H/2)*scale))
	want := theme.Dark().Popover
	if diff := int(px.R) - int(want.R); diff < -3 || diff > 3 {
		t.Errorf("dark surface = %v, want %+v", px, want)
	}
}

func TestLongActionFitsNarrowWindow(t *testing.T) {
	h := newHarness(220)
	h.add(ui.Toast{Title: "Saved", Type: "info", Action: "A very long action", Timeout: -1})
	h.tt.Advance(time.Second)
	b := status(t, h)
	for _, name := range []string{"A very long action", "Close toast"} {
		a, ok := h.tt.AccessByRole(ui.RoleButton, name)
		if !ok || a.Bounds.X < b.X || a.Bounds.X+a.Bounds.W > b.X+b.W {
			t.Errorf("%s outside toast: %+v, toast %+v", name, a.Bounds, b)
		}
	}
}
