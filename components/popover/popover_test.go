package popover

import (
	"testing"

	"github.com/egoist/mygo/ui"
	btn "github.com/mingslife/shadcn-mygo/components/button"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestTriggerTogglesPanel(t *testing.T) {
	open := false
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Children(func() {
			b := btn.Button(c, "Open", btn.ButtonProps{Variant: btn.Outline, Title: "Open"})
			Popover(c, b, &open, Props{}, func() {
				ui.Text(c, "Dimensions")
			})
		})
	}, 400, 300)
	if err := tt.Click("Open"); err != nil {
		t.Fatal(err)
	}
	if !open {
		t.Fatal("clicking the trigger did not open")
	}
	if _, ok := tt.AccessByRole(ui.RolePopup, ""); !ok {
		t.Errorf("no popup exposed; texts %q", tt.Texts())
	}
	if err := tt.Click("Open"); err != nil {
		t.Fatal(err)
	}
	if open {
		t.Error("clicking the trigger again did not close")
	}
}
