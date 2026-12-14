package toggle

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestClickStaysPressed(t *testing.T) {
	on := false
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Children(func() {
			Toggle(c, &on, "Bold", Props{Title: "Bold"})
		})
	}, 320, 200)
	if err := tt.Click("Bold"); err != nil {
		t.Fatal(err)
	}
	if !on {
		t.Error("toggle did not stay pressed")
	}
}
