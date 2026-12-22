package breadcrumb

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestRendersEveryStep(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Padding(20).Children(func() {
			Breadcrumb(c, Props{Items: []Item{
				{Label: "Home", Link: true},
				{Ellipsis: true},
				{Label: "Components", Link: true},
				{Label: "Breadcrumb"},
			}})
		})
	}, 500, 120)
	// The ellipsis is the dots icon now, not a text glyph.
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
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Padding(20).Children(func() {
			// The last frame wins, so only a click counts: a settled frame
			// after it reports nothing.
			if _, chosen := Breadcrumb(c, Props{Items: []Item{
				{Label: "Home", Link: true},
				{Label: "Components", Link: true},
			}}); chosen >= 0 {
				got = chosen
			}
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
