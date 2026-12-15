package togglegroup

import (
	"testing"

	"github.com/egoist/mygo/ui"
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
