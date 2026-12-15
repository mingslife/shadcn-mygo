package dropdownmenu

import (
	"testing"

	"github.com/egoist/mygo/ui"
	btn "github.com/mingslife/shadcn-mygo/components/button"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestItemClickReports(t *testing.T) {
	open := false
	clicked := false
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Children(func() {
			b := btn.Button(c, "Open", btn.ButtonProps{Variant: btn.Outline, Title: "Open"})
			Menu(c, b, &open, Props{}, func() {
				_, chosen := Item(c, "Duplicate", ItemProps{})
				if chosen {
					clicked = true
					open = false
				}
			})
		})
	}, 400, 300)
	if err := tt.Click("Open"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Duplicate"); err != nil {
		t.Fatal(err)
	}
	if !clicked {
		t.Error("item click not reported")
	}
}
