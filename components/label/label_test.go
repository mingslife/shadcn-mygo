package label

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestLabelNamesControl(t *testing.T) {
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
			Label("Email", Props{})
		})
	}, 320, 200)
	found := false
	for _, s := range tt.Texts() {
		if s == "Email" {
			found = true
		}
	}
	if !found {
		t.Errorf("label text missing; texts %q", tt.Texts())
	}
}
