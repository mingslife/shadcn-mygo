package plan

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestPlanCollapse(t *testing.T) {
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		theme.Apply()
		Plan(open, Props{Title: "Migration Plan", Description: "3 steps"}, func() {
			ui.Text("1. Upgrade go.mod")
		})
	}, 420, 180)
	if !tt.HasText("1. Upgrade go.mod") {
		t.Fatal("plan body missing")
	}
	if err := tt.Click("Migration Plan"); err != nil {
		t.Fatal(err)
	}
	if tt.HasText("1. Upgrade go.mod") {
		t.Fatal("plan did not collapse")
	}
}
