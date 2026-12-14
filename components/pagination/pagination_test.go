package pagination

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// A short trail lists every page, with the current one outlined.
func TestShortTrail(t *testing.T) {
	if got := trail(1, 3, 1); len(got) != 3 || got[0] != 1 || got[2] != 3 {
		t.Errorf("trail(1, 3, 1) = %v, want 1 2 3", got)
	}
}

// A long trail keeps the first and last pages and those around the current one,
// with an ellipsis (0) where the rest would be.
func TestLongTrail(t *testing.T) {
	got := trail(5, 10, 1)
	want := []int{1, 0, 4, 5, 6, 0, 10}
	if len(got) != len(want) {
		t.Fatalf("trail(5, 10, 1) = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("trail(5, 10, 1) = %v, want %v", got, want)
		}
	}
	// Near the start, the tail collapses instead.
	if got := trail(2, 10, 1); got[len(got)-2] != 0 {
		t.Errorf("trail(2, 10, 1) = %v, want an ellipsis before the last page", got)
	}
}

func newHarness(t *testing.T, page *int, count int) *ui.Tester {
	t.Helper()
	return ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Children(func() {
			Pagination(c, page, count, Props{})
		})
	}, 560, 120)
}

// Clicking a page writes it into the flag, and Previous and Next step one page.
func TestClicks(t *testing.T) {
	page := 2
	tt := newHarness(t, &page, 5)
	if err := tt.Click("3"); err != nil {
		t.Fatal(err)
	}
	if page != 3 {
		t.Errorf("clicking page 3 left the page at %d", page)
	}
	if err := tt.Click("Next"); err != nil {
		t.Fatal(err)
	}
	if page != 4 {
		t.Errorf("Next left the page at %d, want 4", page)
	}
	if err := tt.Click("Previous"); err != nil {
		t.Fatal(err)
	}
	if page != 3 {
		t.Errorf("Previous left the page at %d, want 3", page)
	}
}

// Previous and Next do nothing at the ends of the trail.
func TestEndsDisabled(t *testing.T) {
	page := 1
	tt := newHarness(t, &page, 3)
	if err := tt.Click("Previous"); err != nil {
		t.Fatal(err)
	}
	if page != 1 {
		t.Errorf("Previous on the first page left the page at %d", page)
	}
	page = 3
	if err := tt.Click("Next"); err != nil {
		t.Fatal(err)
	}
	if page != 3 {
		t.Errorf("Next on the last page left the page at %d", page)
	}
}
