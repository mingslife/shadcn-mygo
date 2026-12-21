package scrollfade

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestScrollFadeRenders(t *testing.T) {
	tt := ui.NewTester(func() {
		theme.Apply()
		ScrollFade(Props{Height: 100, Width: 240}, func() {
			ui.Column().Children(func() {
				for i := range 10 {
					ui.Textf("Line %d", i)
				}
			})
		})
	}, 300, 200)
	if !tt.HasText("Line 0") {
		t.Fatal("scrollfade content missing")
	}
}
