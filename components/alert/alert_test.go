package alert

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

var checkIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><path d="m9 12 2 2 4-4"/></svg>`))

// The alert is nova's: py-2 px-2.5, gap-0.5, rounded-lg, a 16px leading icon
// and text-sm lines at the 20 DIP line height.
func TestMetrics(t *testing.T) {
	var e ui.Element
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			e = Alert("Account updated successfully",
				"Your profile information has been saved. Changes will be reflected immediately.",
				Props{Icon: checkIcon}).Style(s.Width(448))
		})
	}, 500, 200)
	b := e.LayoutBounds()
	if b.W != 448 {
		t.Errorf("alert width %v, want 448", b.W)
	}
	title, ok := tt.Find("Account updated successfully")
	if !ok {
		t.Fatal("the title is not drawn")
	}
	desc, ok := tt.Find("Your profile information has been saved. Changes will be reflected immediately.")
	if !ok {
		t.Fatal("the description is not drawn")
	}
	// 16px icon + 8 gap after the 10 padding and 1 border; the text fills the
	// rest, and the two lines are 20 DIPs each with 2 between them.
	if title.X != 35 || title.W != 402 || title.H != 20 {
		t.Errorf("title rect %+v, want x 35, width 402, height 20", title)
	}
	if desc.X != 35 || desc.W != 402 || desc.Y != title.Y+22 || int(desc.H)%20 != 0 {
		t.Errorf("description rect %+v, want x 35, width 402, y %v, height a multiple of 20", desc, title.Y+22)
	}
	if want := float32(16 + 2 + title.H + 2 + desc.H); b.H != want {
		t.Errorf("alert height %v, want %v", b.H, want)
	}
}

// The action sits at top-2 end-2 and the content keeps clear of it: the
// alert's trailing padding is 72, as shadcn's pr-18.
func TestActionClearsText(t *testing.T) {
	var e ui.Element
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			e = Alert("Dark mode is now available",
				"Enable it under your profile settings to get started.",
				Props{Action: func() {
					ui.Button("Enable").Style(s.Height(24), s.Padding(0, 8, 0, 8))
				}}).Style(s.Width(448))
		})
	}, 500, 200)
	title, ok := tt.Find("Dark mode is now available")
	if !ok {
		t.Fatal("the title is not drawn")
	}
	if title.X != 11 || title.W != 364 {
		t.Errorf("title rect %+v, want x 11, width 364 (448 - 2 border - 10 padding - 72)", title)
	}
	desc, ok := tt.Find("Enable it under your profile settings to get started.")
	if !ok {
		t.Fatal("the description is not drawn")
	}
	button, ok := tt.Find("Enable")
	if !ok {
		t.Fatal("the action is not drawn")
	}
	if right := button.X + button.W; right > 448-1-8+0.5 {
		t.Errorf("action right edge %v, want at most %v", right, 448-1-8)
	}
	b := e.LayoutBounds()
	// The description wraps to whole 20 DIP lines, whose count depends on the
	// platform's font.
	if want := float32(16 + 2 + title.H + 2 + desc.H); b.H != want {
		t.Errorf("alert height %v, want %v", b.H, want)
	}
}

// The surface is the theme's card, not the page background (they differ in
// the dark appearance), and the destructive variant tints the text and icon.
func TestSurfaceAndDestructive(t *testing.T) {
	var defaultEl, destructiveEl ui.Element
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(16), s.Padding(20)).Children(func() {
			defaultEl = Alert("Account updated successfully",
				"Your profile information has been saved.",
				Props{Icon: checkIcon}).Style(s.Width(448))
			destructiveEl = Alert("Payment failed",
				"Your payment could not be processed.",
				Props{Variant: Destructive, Icon: checkIcon}).Style(s.Width(448))
		})
	}, 500, 300)
	tt.SetDark(true)
	tt.Frame()

	img := tt.Image()
	scale := float32(img.Bounds().Dx()) / 500
	sample := func(b ui.Rect) s.Color {
		// The bottom padding strip, clear of the text.
		px := img.RGBAAt(int((b.X+b.W/2)*scale), int((b.Y+b.H-4)*scale))
		return s.RGB(px.R, px.G, px.B)
	}
	card := sample(defaultEl.LayoutBounds())
	if got, want := card, theme.Dark().Card; !near(got, want) {
		t.Errorf("alert surface %v, want the dark card %v", got, want)
	}
	if near(card, theme.Dark().Background) {
		t.Errorf("alert surface %v is the page background, want the card", card)
	}

	reddish := func(b ui.Rect) int {
		n := 0
		x0, x1 := int(b.X*scale), int((b.X+b.W-1)*scale)
		y0, y1 := int(b.Y*scale), int((b.Y+b.H-1)*scale)
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				px := img.RGBAAt(x, y)
				if int(px.R)-int(px.G) > 60 {
					n++
				}
			}
		}
		return n
	}
	if n := reddish(destructiveEl.LayoutBounds()); n < 20 {
		t.Errorf("the destructive alert has %d red pixels, want its text and icon tinted", n)
	}
	if n := reddish(defaultEl.LayoutBounds()); n != 0 {
		t.Errorf("the default alert has %d red pixels, want none", n)
	}
}

func near(a, b s.Color) bool {
	d := func(x, y uint8) bool {
		diff := int(x) - int(y)
		return diff >= -2 && diff <= 2
	}
	return d(a.R, b.R) && d(a.G, b.G) && d(a.B, b.B)
}
