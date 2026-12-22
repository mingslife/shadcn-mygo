package attachment

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// The card draws its title and size, and the hover × reports the removal.
func TestRemove(t *testing.T) {
	removed := false
	scroll := ui.NewScrollState()
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			Group(scroll, func() {
				Attachment(Props{
					Title: "report.pdf", Description: "2.4 MB", Removable: true,
					OnRemove: func() { removed = true },
				})
			})
		})
	}, 480, 160)
	if !tt.HasText("report.pdf") || !tt.HasText("2.4 MB") {
		t.Fatal("the card's texts are not drawn")
	}
	card, _ := tt.Find("report.pdf")
	tt.MoveTo(ui.Point{X: card.X + 10, Y: card.Y + card.H/2})
	tt.Frame()
	if err := tt.Click("Remove"); err != nil {
		t.Fatal(err)
	}
	if !removed {
		t.Fatal("the × did not report the removal")
	}
}
