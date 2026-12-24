package attachment

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// The cards match the docs' sizes: default 58, sm 47, xs 38, vertical 120×163.5.
func TestMetrics(t *testing.T) {
	var def, sm, xs, vert ui.Element
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(384)).Children(func() {
			def = Attachment(Props{Title: "Default attachment", Description: "PDF · 2.4 MB"})
			sm = Attachment(Props{Title: "Small attachment", Description: "PDF · 2.4 MB", Size: SizeSM})
			xs = Attachment(Props{Title: "Extra small attachment", Size: SizeXS})
			vert = Attachment(Props{Title: "workspace.png", Description: "PNG · 820 KB", Vertical: true})
		})
	}, 480, 500)
	tt.Frame()
	for _, c := range []struct {
		name string
		e    ui.Element
		w, h float32
	}{
		{"default", def, 384, 58},
		{"sm", sm, 384, 47},
		{"xs", xs, 384, 38},
		{"vertical", vert, 120, 163.5},
	} {
		r := c.e.LayoutBounds()
		if r.W != c.w || r.H != c.h {
			t.Errorf("%s: got %v×%v, want %v×%v", c.name, r.W, r.H, c.w, c.h)
		}
	}
}

// The group fades the edge that has more cards beyond it, as scroll-fade-x:
// no fade at the start edge, a fade at the end; both once scrolled.
func TestGroupFade(t *testing.T) {
	scroll := ui.NewScrollState()
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(384), s.Height(s.Fill)).Children(func() {
			Group(scroll, func() {
				for i := 0; i < 4; i++ {
					ui.Box().Style(s.Width(200), s.Height(48), s.NoShrink(true), s.Background(s.RGB(255, 0, 0)))
				}
			})
		})
	}, 384, 100)
	pixel := func(x float32) (r, g, b uint8) {
		img := tt.Image()
		scale := float32(img.Bounds().Dx()) / 384
		px := img.RGBAAt(int(x*scale), int(30*scale))
		return px.R, px.G, px.B
	}
	tt.Frame()
	tt.Frame()
	if r, g, b := pixel(2); r != 255 || g != 0 || b != 0 {
		t.Errorf("start edge faded at rest: %v,%v,%v", r, g, b)
	}
	if r, _, b := pixel(380); r != 255 || b < 150 {
		t.Errorf("end edge not faded at rest: %v,%v", r, b)
	}
	scroll.ScrollTo(200, 0)
	tt.Frame()
	tt.Frame()
	if r, _, b := pixel(2); r != 255 || b < 200 {
		t.Errorf("start edge not faded after scrolling: %v,%v", r, b)
	}
	if r, g, b := pixel(100); r != 255 || g != 0 || b != 0 {
		t.Errorf("unfaded middle changed: %v,%v,%v", r, g, b)
	}
}

// The card draws its title and size, and the hover × reports the removal.
func TestRemove(t *testing.T) {
	removed := false
	scroll := ui.NewScrollState()
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			Group(scroll, func() {
				Attachment(Props{
					Title: "report.pdf", Description: "2.4 MB", Removable: true,
					OnRemove: func() { removed = true },
				})
			})
		})
	}, 480, 160)
	if !tt.HasText("report.pdf") || !tt.HasText("2.4 MB") {
		t.Fatal("the card's texts are not drawn")
	}
	card, _ := tt.Find("report.pdf")
	tt.MoveTo(ui.Point{X: card.X + 10, Y: card.Y + card.H/2})
	tt.Frame()
	if err := tt.Click("Remove"); err != nil {
		t.Fatal(err)
	}
	if !removed {
		t.Fatal("the × did not report the removal")
	}
}
