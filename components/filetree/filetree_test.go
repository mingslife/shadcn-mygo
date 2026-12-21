package filetree

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestFileTreeSelectAndToggle(t *testing.T) {
	open := ui.NewSignal(true)
	sel := ui.NewSignal("")
	tt := ui.NewTester(func() {
		theme.Apply()
		FileTree(func() {
			Folder("components", open, func() {
				File("components/drawer/drawer.go", "drawer.go", sel)
			})
		})
	}, 360, 160)
	if err := tt.Click("drawer.go"); err != nil {
		t.Fatal(err)
	}
	if sel.Get() != "components/drawer/drawer.go" {
		t.Fatalf("selected=%q", sel.Get())
	}
	if err := tt.Click("components"); err != nil {
		t.Fatal(err)
	}
	if tt.HasText("drawer.go") {
		t.Fatal("folder did not collapse")
	}
}
