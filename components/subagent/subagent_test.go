package subagent

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestSubagentToggle(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.Apply()
		Subagent(open, Props{Name: "Codebase Researcher", Description: "Scanning components", Status: Done}, func() {
			ui.Text("Found 65 packages.")
		})
	}, 420, 160)
	if err := tt.Click("Codebase Researcher"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Found 65 packages.") {
		t.Fatal("subagent output not shown")
	}
}
