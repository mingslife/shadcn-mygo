package datatable

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// The header cycles ascending, descending, unsorted, and another column
// takes the sort over.
func TestSortCycle(t *testing.T) {
	var s Sort
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Padding(16).Children(func() {
			ui.Row(c).FillWidth().Children(func() {
				SortHeader(c, "Email", "email", &s)
				SortHeader(c, "Amount", "amount", &s)
			})
		})
	}, 480, 160)
	click := func(label string) {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	click("Email")
	if s.Key != "email" || s.Desc {
		t.Fatalf("first click: %+v, want email asc", s)
	}
	click("Email")
	if s.Key != "email" || !s.Desc {
		t.Fatalf("second click: %+v, want email desc", s)
	}
	click("Email")
	if s.Key != "" {
		t.Fatalf("third click: %+v, want unsorted", s)
	}
	click("Amount")
	if s.Key != "amount" || s.Desc {
		t.Fatalf("other column: %+v, want amount asc", s)
	}
}
