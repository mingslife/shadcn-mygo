package marker

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

var info = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><path d="M12 16v-4"/><path d="M12 8h.01"/></svg>`))

// Each variant draws its note; the separator centers it between hairlines.
func TestVariants(t *testing.T) {
	for _, v := range []Variant{Default, Separator, Border} {
		v := v
		tt := ui.NewTester(func() {
			theme.Apply()
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24)).Children(func() {
				Marker(v, func() {
					Icon(info)
					Content("Verified")
				})
			})
		}, 320, 120)
		if !tt.HasText("Verified") {
			t.Fatalf("variant %d does not draw its note", v)
		}
		if v != Separator {
			continue
		}
		// The hairlines sit left and right of the centered note: a border
		// pixel on the row's midline near each edge, none under the note.
		note, _ := tt.Find("Verified")
		img := tt.Image()
		y := int(note.Y + note.H/2)
		ink := func(x int) bool {
			p := img.RGBAAt(x, y)
			return p.R < 250
		}
		if !ink(30) || !ink(289) {
			t.Error("the separator hairlines are not drawn on both sides")
		}
		if ink(int(note.X + note.W/2 - 30)) {
			t.Error("a hairline runs under the note")
		}
	}
}
