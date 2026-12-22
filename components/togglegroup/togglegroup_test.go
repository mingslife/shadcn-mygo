package togglegroup

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/toggle"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestItemsToggleIndependently(t *testing.T) {
	bold, italic := false, false
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Children(func() {
			Group(c, Props{}, func() {
				Item(c, &bold, "Bold", nil)
				Item(c, &italic, "Italic", nil)
			})
		})
	}, 320, 200)
	if err := tt.Click("Bold"); err != nil {
		t.Fatal(err)
	}
	if !bold || italic {
		t.Errorf("bold=%v italic=%v, want bold only", bold, italic)
	}
	if err := tt.Click("Italic"); err != nil {
		t.Fatal(err)
	}
	if !bold || !italic {
		t.Errorf("bold=%v italic=%v, want both", bold, italic)
	}
}

// The default spacing is 2 units (8px); spacing 0 joins the items edge to
// edge.
func TestSpacing(t *testing.T) {
	for _, tc := range []struct {
		name    string
		spacing *int
		gap     float32
	}{
		{"default", nil, 8},
		{"connected", new(int), 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, b := false, false
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Apply(c)
				ui.Column(c).Fill().Center().Children(func() {
					Group(c, Props{Variant: toggle.Outline, Spacing: tc.spacing}, func() {
						Item(c, &a, "A", nil).Label("A")
						Item(c, &b, "B", nil).Label("B")
					})
				})
			}, 320, 200)
			tt.Advance(50 * time.Millisecond)
			aa, ok := tt.Access("A")
			if !ok {
				t.Fatal("item A not found")
			}
			bb, ok := tt.Access("B")
			if !ok {
				t.Fatal("item B not found")
			}
			gap := bb.Bounds.X - (aa.Bounds.X + aa.Bounds.W)
			if gap < tc.gap-0.5 || gap > tc.gap+0.5 {
				t.Errorf("gap = %v, want %v", gap, tc.gap)
			}
		})
	}
}
