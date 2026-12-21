package reasoning

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestReasoningToggle(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.Apply()
		Reasoning(open, Props{Duration: 4}, func() {
			ui.Text("Checked edge cases first.")
		})
	}, 400, 160)
	if !tt.HasText("Thought for 4s") {
		t.Fatal("reasoning header missing")
	}
	if tt.HasText("Checked edge cases first.") {
		t.Fatal("reasoning should start collapsed")
	}
	if err := tt.Click("Thought for 4s"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Checked edge cases first.") {
		t.Fatal("reasoning did not expand")
	}
}
