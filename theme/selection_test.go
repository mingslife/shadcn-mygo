package theme

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestSelectionAndScrollbarSet(t *testing.T) {
	for _, th := range []*ui.Theme{lightTheme, darkTheme} {
		if th.Selection.A == 0 {
			t.Errorf("theme dark=%v: Selection transparent, selected text would show no highlight", th.Dark)
		}
		if th.Scrollbar.A == 0 {
			t.Errorf("theme dark=%v: Scrollbar transparent", th.Dark)
		}
	}
}
