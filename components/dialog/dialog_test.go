package dialog

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestOpenShowsPanelAndEscapeCloses(t *testing.T) {
	open := true
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Children(func() {
			Dialog(c, &open, Props{Title: "Edit profile"}, func() {
				Header(c, "Edit profile", "Make changes to your profile here.")
			})
		})
	}, 480, 320)
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Edit profile"); !ok {
		t.Fatal("dialog not exposed while open")
	}
	tt.Key(0, ui.KeyEscape)
	if open {
		t.Error("Escape did not close the dialog")
	}
}
