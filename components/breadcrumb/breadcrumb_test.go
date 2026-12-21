package breadcrumb

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestRendersEveryStep(t *testing.T) {
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
			Breadcrumb(Props{Items: []Item{
				{Label: "Home", Link: true},
				{Ellipsis: true},
				{Label: "Components", Link: true},
				{Label: "Breadcrumb"},
			}})
		})
	}, 500, 120)
	for _, want := range []string{"Home", "Components", "Breadcrumb"} {
		if !tt.HasText(want) {
			t.Errorf("%q is not drawn", want)
		}
	}
}

// A link reports the click; the page, the last step, is text even when it is
// marked as a link.
func TestLinkReportsClick(t *testing.T) {
	got := -1
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
			Breadcrumb(Props{
				Items: []Item{
					{Label: "Home", Link: true, OnClick: func() { got = 0 }},
					{Label: "Components", Link: true, OnClick: func() { got = 1 }},
				},
			})
		})
	}, 500, 120)
	if err := tt.Click("Home"); err != nil {
		t.Fatal(err)
	}
	if got != 0 {
		t.Errorf("clicking the first step reported %d, want 0", got)
	}
	if err := tt.Click("Components"); err != nil {
		t.Fatal(err)
	}
	if got != 0 {
		t.Errorf("clicking the page step reported %d, want no click", got)
	}
}
