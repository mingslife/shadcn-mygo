package drawer

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestDrawerOpensAndCloses(t *testing.T) {
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			Drawer(open, Props{Title: "Move Goal"}, func() {
				Header("Move Goal", "Set your daily activity goal.")
				Footer(func() {
					ui.Button("Done").OnClick(func() { open.Set(false) })
				})
			})
		})
	}, 640, 480)
	if !tt.HasText("Move Goal") {
		t.Fatal("drawer content not rendered")
	}
	if err := tt.Click("Done"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(slideDuration * 2)
	tt.Frame()
	if tt.HasText("Move Goal") {
		t.Fatal("drawer did not close")
	}
}
