package dropdownmenu

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	btn "github.com/mingslife/shadcn-mygo/components/button"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestItemClickReports(t *testing.T) {
	open := ui.NewSignal(false)
	clicked := false
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			b := btn.Button("Open", btn.ButtonProps{Variant: btn.Outline, Title: "Open"})
			Menu(b, open, Props{}, func() {
				Item("Duplicate", ItemProps{}).OnClick(func() {
					clicked = true
					open.Set(false)
				})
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
