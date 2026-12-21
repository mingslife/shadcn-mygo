package suggestion

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestSuggestionClick(t *testing.T) {
	picked := ""
	tt := ui.NewTester(func() {
		theme.Apply()
		Suggestions(func() {
			Suggestion("Explain this code", func() { picked = "explain" })
			Suggestion("Write tests", func() { picked = "tests" })
		})
	}, 400, 100)
	if err := tt.Click("Write tests"); err != nil {
		t.Fatal(err)
	}
	if picked != "tests" {
		t.Fatalf("picked=%q, want tests", picked)
	}
}
