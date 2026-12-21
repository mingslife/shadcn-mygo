package chainofthought

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestChainOfThoughtRenders(t *testing.T) {
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		theme.Apply()
		ChainOfThought(open, "Reasoning Steps", func() {
			Step("Search docs", "Looking up API", Complete, nil, func() {
				SearchResults("go.dev", "mygo")
			})
			Step("Draft fix", "", Active, nil)
		})
	}, 420, 200)
	if !tt.HasText("Search docs") || !tt.HasText("go.dev") {
		t.Fatal("chainofthought steps missing")
	}
}
