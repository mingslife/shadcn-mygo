package label

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestLabelNamesControl(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Children(func() {
			Label(c, "Email", Props{})
		})
	}, 320, 200)
	found := false
	for _, s := range tt.Texts() {
		if s == "Email" {
			found = true
		}
	}
	if !found {
		t.Errorf("label text missing; texts %q", tt.Texts())
	}
}
