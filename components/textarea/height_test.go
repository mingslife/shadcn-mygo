package textarea

import (
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func boundsOf(t *testing.T, tt *ui.Tester, name string) ui.Rect {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleTextField, name)
	if !ok {
		t.Fatalf("no field %q; texts %q", name, tt.Texts())
	}
	return info.Bounds
}

func TestAutoGrowsWithContent(t *testing.T) {
	value := ui.NewSignal("")
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			Textarea(value, Props{Placeholder: "grow"}).Style(s.Width(240)).Label("grow")
		})
	}, 320, 260)
	before := boundsOf(t, tt, "grow").H
	tt.Key(0, ui.KeyTab)
	tt.Type(strings.Repeat("line\n", 8))
	tt.Advance(200 * time.Millisecond)
	after := boundsOf(t, tt, "grow").H
	if after <= before {
		t.Errorf("field did not grow: %v -> %v", before, after)
	}
}

func TestFixedHeightStays(t *testing.T) {
	value := ui.NewSignal("")
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			Textarea(value, Props{Height: 120}).Style(s.Width(240)).Label("fixed")
		})
	}, 320, 260)
	if h := boundsOf(t, tt, "fixed").H; h != 120 {
		t.Fatalf("fixed height = %v, want 120", h)
	}
	tt.Key(0, ui.KeyTab)
	tt.Type(strings.Repeat("line\n", 10))
	tt.Advance(200 * time.Millisecond)
	if h := boundsOf(t, tt, "fixed").H; h != 120 {
		t.Errorf("fixed height changed with content: %v", h)
	}
}

func TestMaxRowsCapsGrowth(t *testing.T) {
	value := ui.NewSignal("")
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			Textarea(value, Props{MinRows: 2, MaxRows: 4}).Style(s.Width(240)).Label("capped")
		})
	}, 320, 300)
	tt.Key(0, ui.KeyTab)
	tt.Type(strings.Repeat("line\n", 12))
	tt.Advance(200 * time.Millisecond)
	h := boundsOf(t, tt, "capped").H
	// 4 lines at 14px font ≈ 4×17 + 16 padding + 2 border ≈ 86; allow slack.
	if h > 110 {
		t.Errorf("growth not capped at MaxRows=4: height %v", h)
	}
}
