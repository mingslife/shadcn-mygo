package tabs

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestClickChoosesTab(t *testing.T) {
	selected := 0
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Children(func() {
			Tabs(c, &selected, []string{"Account", "Password"})
		})
	}, 320, 200)
	if err := tt.Click("Password"); err != nil {
		t.Fatal(err)
	}
	if selected != 1 {
		t.Errorf("selected = %d, want 1", selected)
	}
}
