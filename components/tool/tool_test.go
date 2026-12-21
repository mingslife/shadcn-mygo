package tool

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestToolExpand(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.Apply()
		Tool(open, Props{
			Name:       "search_files",
			State:      Completed,
			Parameters: `{"query":"drawer"}`,
			Output:     `["drawer.go"]`,
		})
	}, 420, 200)
	if tt.HasText("PARAMETERS") {
		t.Fatal("tool should start collapsed")
	}
	if err := tt.Click("search_files"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("PARAMETERS") || !tt.HasText(`["drawer.go"]`) {
		t.Fatal("tool did not expand")
	}
}
