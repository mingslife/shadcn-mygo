package task

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestTaskRendersFiles(t *testing.T) {
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		theme.Apply()
		Task(open, "Searching codebase", func() {
			Item("Read", "go.mod", "example/main.go")
		})
	}, 400, 140)
	if !tt.HasText("go.mod") || !tt.HasText("example/main.go") {
		t.Fatal("task files missing")
	}
}
