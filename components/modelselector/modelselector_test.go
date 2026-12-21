package modelselector

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestModelSelectorPicks(t *testing.T) {
	sel := ui.NewSignal("gemini-2.5-pro")
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		theme.Apply()
		ModelSelector(sel, open, Props{
			Models: []Model{
				{ID: "gemini-2.5-pro", Name: "Gemini 2.5 Pro", Provider: "Google"},
				{ID: "claude-sonnet", Name: "Claude Sonnet", Provider: "Anthropic"},
			},
		})
	}, 420, 260)
	if err := tt.Click("Claude Sonnet"); err != nil {
		t.Fatal(err)
	}
	if sel.Get() != "claude-sonnet" {
		t.Fatalf("selected=%q, want claude-sonnet", sel.Get())
	}
}
