package attachment

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// The card draws its title and size, and the hover × reports the removal.
func TestRemove(t *testing.T) {
	removed := false
	var scroll ui.ScrollState
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Padding(16).Children(func() {
			Group(c, &scroll, func() {
				if _, x := Attachment(c, Props{
					Title: "report.pdf", Description: "2.4 MB", Removable: true,
				}); x {
					removed = true
				}
			})
		})
	}, 480, 160)
	if !tt.HasText("report.pdf") || !tt.HasText("2.4 MB") {
		t.Fatal("the card's texts are not drawn")
	}
	card, _ := tt.Find("report.pdf")
	tt.Move(card.X+10, card.Y+card.H/2)
	tt.Frame()
	if err := tt.Click("Remove"); err != nil {
		t.Fatal(err)
	}
	if !removed {
		t.Fatal("the × did not report the removal")
	}
}
