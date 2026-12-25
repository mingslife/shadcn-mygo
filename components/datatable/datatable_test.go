package datatable

import (
	"math"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// The header button follows the nova ghost button: the cell's p-2 (8) and the
// button's px-2.5 (10) put the label 18 from the cell's start.
func TestSortHeaderMetrics(t *testing.T) {
	s := ui.NewSignal(Sort{})
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			SortHeader("Email", "email", s)
		})
	}, 240, 80)
	r, ok := tt.Find("Email")
	if !ok {
		t.Fatal("the label is not drawn")
	}
	if math.Abs(float64(r.X-18)) > 0.01 {
		t.Errorf("label at x=%v, want 18 (p-2 8 + px-2.5 10)", r.X)
	}
}

func TestSortCycle(t *testing.T) {
	s := ui.NewSignal(Sort{})
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(16)).Children(func() {
			ui.Row().Style(style.Width(style.Fill)).Children(func() {
				SortHeader("Email", "email", s)
				SortHeader("Amount", "amount", s)
			})
		})
	}, 480, 160)
	click := func(label string) {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	click("Email")
	if v := s.Get(); v.Key != "email" || v.Desc {
		t.Fatalf("first click: %+v, want email asc", v)
	}
	click("Email")
	if v := s.Get(); v.Key != "email" || !v.Desc {
		t.Fatalf("second click: %+v, want email desc", v)
	}
	click("Email")
	if v := s.Get(); v.Key != "" {
		t.Fatalf("third click: %+v, want unsorted", v)
	}
	click("Amount")
	if v := s.Get(); v.Key != "amount" || v.Desc {
		t.Fatalf("other column: %+v, want amount asc", v)
	}
}
