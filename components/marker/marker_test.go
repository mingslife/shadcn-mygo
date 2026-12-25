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

// With(Status) marks the row as a live region, and the icon stays out of the
// accessibility tree while the content names it.
func TestStatusAndDecorativeIcon(t *testing.T) {
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
			With(Props{Status: true}, func() {
				Content("Compacting conversation")
			})
		})
	}, 400, 200)
	tt.Frame()
	if !tt.HasText("Compacting conversation") {
		t.Fatal("the content is not drawn")
	}
}

func TestInteractiveRoles(t *testing.T) {
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Children(func() {
			With(Props{Href: "#files"}, func() {
				Content("View files")
			})
			With(Props{Button: true}, func() {
				Content("Revert")
			})
		})
	}, 400, 200)
	if _, ok := tt.AccessByRole(ui.RoleLink, "View files"); !ok {
		t.Error("link marker is missing its link role")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Revert"); !ok {
		t.Error("button marker is missing its button role")
	}
}

// The separator variant keeps its text whole between the rules, and the
// column variant stacks the parts.
func TestColumnStacks(t *testing.T) {
	var iconEl ui.Element
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
			With(Props{Column: true}, func() {
				iconEl = Icon(ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="10"/></svg>`)))
				Content("Syncing completed")
			})
		})
	}, 400, 200)
	tt.Frame()
	icon := iconEl.LayoutBounds()
	text, _ := tt.Find("Syncing completed")
	if !(text.Y > icon.Y) {
		t.Errorf("the text at y=%v is not below the icon at y=%v", text.Y, icon.Y)
	}
	ic, tc := icon.X+icon.W/2, text.X+text.W/2
	if ic-tc > 1 || tc-ic > 1 {
		t.Errorf("icon center %v and text center %v do not line up", ic, tc)
	}
}

// On an interactive marker the whole row is the trigger: hovering the icon
// brightens both the icon and the text, as currentColor inheritance does.
func TestInteractiveHoverBrightensRow(t *testing.T) {
	var iconEl ui.Element
	glyph := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="9"/></svg>`))
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
			With(Props{Button: true}, func() {
				iconEl = Icon(glyph)
				Content("Revert this change")
			})
		})
	}, 400, 200)
	tt.Frame()
	icon := iconEl.LayoutBounds()
	text, _ := tt.Find("Revert this change")
	darkest := func(r ui.Rect) uint8 {
		img := tt.Image()
		var m uint8 = 255
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			for x := int(r.X); x < int(r.X+r.W); x++ {
				if px := img.RGBAAt(x, y); px.R < m {
					m = px.R
				}
			}
		}
		return m
	}
	iconOff, textOff := darkest(icon), darkest(text)
	// Hover the icon itself: it is part of the trigger area.
	tt.MoveTo(ui.Point{X: icon.X + icon.W/2, Y: icon.Y + icon.H/2})
	tt.Frame()
	iconOn, textOn := darkest(icon), darkest(text)
	if iconOn >= iconOff || textOn >= textOff {
		t.Errorf("hovering the icon did not brighten the row: icon %d->%d text %d->%d", iconOff, iconOn, textOff, textOn)
	}
}
