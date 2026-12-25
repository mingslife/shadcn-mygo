package pagination

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestShortTrail(t *testing.T) {
	if got := trail(1, 3, 1); len(got) != 3 || got[0] != 1 || got[2] != 3 {
		t.Errorf("trail(1, 3, 1) = %v, want 1 2 3", got)
	}
}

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
	if got := trail(2, 10, 1); got[len(got)-2] != 0 {
		t.Errorf("trail(2, 10, 1) = %v, want an ellipsis before the last page", got)
	}
}

func newHarness(t *testing.T, page *ui.Signal[int], count int) *ui.Tester {
	t.Helper()
	return ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			Pagination(page, count, Props{})
		})
	}, 800, 120)
}

func TestResponsiveSteps(t *testing.T) {
	page := ui.NewSignal(2)
	tt := newHarness(t, page, 5)
	for _, tc := range []struct {
		width float32
		show  bool
	}{{640, true}, {639, false}, {320, false}, {640, true}} {
		tt.Resize(tc.width, 120)
		for _, label := range []string{"Previous", "Next"} {
			_, ok := tt.Find(label)
			if ok != tc.show {
				t.Errorf("width %v: label %q visible=%v, want %v", tc.width, label, ok, tc.show)
			}
		}
		for _, label := range []string{"Go to previous page", "Go to next page"} {
			if _, ok := tt.AccessByRole(ui.RoleButton, label); !ok {
				t.Errorf("width %v: accessible button %q missing", tc.width, label)
			}
		}
	}
	tt.Resize(320, 120)
	if err := tt.Click("Go to next page"); err != nil {
		t.Fatal(err)
	}
	if page.Peek() != 3 {
		t.Fatalf("narrow next click: page=%d, want 3", page.Peek())
	}
}

func TestClicks(t *testing.T) {
	page := ui.NewSignal(2)
	tt := newHarness(t, page, 5)
	if err := tt.Click("3"); err != nil {
		t.Fatal(err)
	}
	if page.Get() != 3 {
		t.Errorf("clicking page 3 left the page at %d", page.Get())
	}
	if err := tt.Click("Next"); err != nil {
		t.Fatal(err)
	}
	if page.Get() != 4 {
		t.Errorf("Next left the page at %d, want 4", page.Get())
	}
	if err := tt.Click("Previous"); err != nil {
		t.Fatal(err)
	}
	if page.Get() != 3 {
		t.Errorf("Previous left the page at %d, want 3", page.Get())
	}
}

func TestEndsDisabled(t *testing.T) {
	page := ui.NewSignal(1)
	tt := newHarness(t, page, 3)
	if err := tt.Click("Previous"); err != nil {
		t.Fatal(err)
	}
	if page.Get() != 1 {
		t.Errorf("Previous on the first page left the page at %d", page.Get())
	}
	page.Set(3)
	tt.Frame()
	if err := tt.Click("Next"); err != nil {
		t.Fatal(err)
	}
	if page.Get() != 3 {
		t.Errorf("Next on the last page left the page at %d", page.Get())
	}
}
