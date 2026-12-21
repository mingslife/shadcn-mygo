package checkpoint

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestCheckpointRestore(t *testing.T) {
	restored := false
	tt := ui.NewTester(func() {
		theme.Apply()
		Checkpoint(Props{Label: "Checkpoint · 2m ago"}, func() {
			Action("Restore", func() { restored = true })
		})
	}, 400, 80)
	if !tt.HasText("Checkpoint · 2m ago") {
		t.Fatal("checkpoint label missing")
	}
	if err := tt.Click("Restore"); err != nil {
		t.Fatal(err)
	}
	if !restored {
		t.Fatal("restore callback not called")
	}
}
