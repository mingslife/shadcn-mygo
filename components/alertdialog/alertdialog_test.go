package alertdialog

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/button"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestTriggerOpensDialog(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
			button.Button("Show Dialog", button.ButtonProps{Variant: button.Outline}).OnClick(func() {
				open.Set(true)
			})
			AlertDialog(open, "Are you absolutely sure?",
				"This action cannot be undone.", func() {
					button.Button("Cancel", button.ButtonProps{Variant: button.Outline}).OnClick(func() {
						open.Set(false)
					})
					button.Button("Continue", button.ButtonProps{}).OnClick(func() {
						open.Set(false)
					})
				})
		})
	}, 480, 400)
	if err := tt.Click("Show Dialog"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(200 * time.Millisecond)
	if !open.Get() {
		t.Fatal("the trigger did not open the dialog")
	}
	if !tt.HasText("Are you absolutely sure?") || !tt.HasText("Continue") {
		t.Fatal("the dialog's title or action is not drawn")
	}
	if err := tt.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(200 * time.Millisecond)
	if open.Get() {
		t.Error("Cancel did not close the dialog")
	}
}

// A backdrop click does not dismiss an alert; Escape does, as Cancel.
func TestBackdropKeepsOpenEscapeCloses(t *testing.T) {
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
			AlertDialog(open, "Are you absolutely sure?",
				"This action cannot be undone.", func() {
					button.Button("Cancel", button.ButtonProps{Variant: button.Outline})
					button.Button("Continue", button.ButtonProps{})
				})
		})
	}, 480, 400)
	tt.Advance(200 * time.Millisecond)
	tt.ClickAt(ui.Point{X: 10, Y: 10}) // the backdrop, far from the panel
	tt.Advance(200 * time.Millisecond)
	if !open.Get() {
		t.Error("a backdrop click closed the alert dialog")
	}
	tt.KeyPress(0, ui.KeyEscape)
	tt.KeyUp(0, ui.KeyEscape)
	tt.Advance(200 * time.Millisecond)
	if open.Get() {
		t.Error("Escape did not close the alert dialog")
	}
}

func TestSmallMediaDraws(t *testing.T) {
	open := ui.NewSignal(true)
	icon := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24"><path d="m7 7 10 10-5 5V2l5 5L7 17" fill="none" stroke="currentColor" stroke-width="2"/></svg>`))
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
			With(open, "Allow accessory to connect?",
				"Do you want to allow the USB accessory to connect to this device?",
				func() {
					button.Button("Don't allow", button.ButtonProps{Variant: button.Outline}).Style(s.Grow(1))
					button.Button("Allow", button.ButtonProps{}).Style(s.Grow(1))
				}, Props{Small: true, Media: icon, MediaDestructive: true})
		})
	}, 480, 400)
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("Allow accessory to connect?") {
		t.Fatal("the small dialog's title is not drawn")
	}
	deny, ok := tt.Find("Don't allow")
	if !ok {
		t.Fatal("the cancel button is not drawn")
	}
	allow, _ := tt.Find("Allow")
	if allow.X-deny.X < 100 {
		t.Errorf("the footer buttons did not grow: labels at %v and %v", deny.X, allow.X)
	}
}

// The dialog is nova's: 384 wide, 16 padding and gaps, a 24 DIP title line
// and 20 DIP description lines, and the footer hugged to the bottom with its
// 16 padding and 32 DIP buttons (plus the 1 DIP border drawn inside).
func TestMetrics(t *testing.T) {
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			AlertDialog(open, "Are you absolutely sure?",
				"This action cannot be undone. This will permanently delete your account from our servers.", func() {
					button.Button("Cancel", button.ButtonProps{Variant: button.Outline})
					button.Button("Continue", button.ButtonProps{})
				})
		})
	}, 480, 400)
	tt.Advance(200 * time.Millisecond)
	panel, ok := tt.AccessByRole(ui.RoleDialog, "Are you absolutely sure?")
	if !ok {
		t.Fatal("the dialog is not drawn")
	}
	desc, ok := tt.Find("This action cannot be undone. This will permanently delete your account from our servers.")
	if !ok {
		t.Fatal("the description is not drawn")
	}
	// The description wraps to whole 20 DIP text-sm lines; how many depends on
	// the platform's font. Everything else in the panel adds 129 DIPs: the 1
	// DIP border, 16 padding, the 24 DIP title, the 6 gap, the 16 gap before
	// the footer, the 65 DIP footer (1 border + 16 + 32 + 16) and the 1 DIP
	// bottom border.
	if desc.H < 20 || int(desc.H)%20 != 0 {
		t.Errorf("description height %v, want a positive multiple of 20", desc.H)
	}
	if p := panel.Bounds; p.W != 384 || p.H != desc.H+129 {
		t.Errorf("panel %v, want 384x%v", p, desc.H+129)
	}
	b := panel.Bounds
	if desc.X != b.X+17 || desc.Y != b.Y+47 || desc.W != 350 {
		t.Errorf("description %v, want x %v y %v w 350", desc, b.X+17, b.Y+47)
	}
	cont, ok := tt.AccessByRole(ui.RoleButton, "Continue")
	if !ok {
		t.Fatal("the Continue button is not drawn")
	}
	c := cont.Bounds
	if c.H != 32 {
		t.Errorf("button height %v, want 32", c.H)
	}
	if gap := b.X + b.W - 17 - (c.X + c.W); gap < -0.5 || gap > 0.5 {
		t.Errorf("button right edge inset %v, want 17 (border and padding)", gap)
	}
	if bottom := b.Y + b.H - 1 - 16; c.Y+c.H > bottom+0.5 || bottom-(c.Y+c.H) > 0.5 {
		t.Errorf("button bottom %v, want %v", c.Y+c.H, bottom)
	}
}

// Small with media puts the 40 DIP tile above the title with 8 below it (mb-2)
// plus the 6 gap, so the description starts 100 DIPs into the header.
func TestSmallMediaSpacing(t *testing.T) {
	open := ui.NewSignal(true)
	icon := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24"><path d="m7 7 10 10-5 5V2l5 5L7 17" fill="none" stroke="currentColor" stroke-width="2"/></svg>`))
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			With(open, "Allow accessory to connect?",
				"Do you want to allow the USB accessory to connect to this device?", func() {
					button.Button("Allow", button.ButtonProps{})
				}, Props{Small: true, Media: icon})
		})
	}, 480, 400)
	tt.Advance(200 * time.Millisecond)
	panel, ok := tt.AccessByRole(ui.RoleDialog, "Allow accessory to connect?")
	if !ok {
		t.Fatal("the dialog is not drawn")
	}
	desc, ok := tt.Find("Do you want to allow the USB accessory to connect to this device?")
	if !ok {
		t.Fatal("the description is not drawn")
	}
	b := panel.Bounds
	if b.W != 320 {
		t.Errorf("panel width %v, want 320", b.W)
	}
	// 1 border + 16 padding + 40 media + 8 mb-2 + 6 gap + 24 title + 6 gap.
	if want := b.Y + 101; desc.Y != want {
		t.Errorf("description y %v, want %v", desc.Y, want)
	}
	// The line count depends on the platform's font; each line is 20 DIPs.
	if desc.H < 20 || int(desc.H)%20 != 0 {
		t.Errorf("description height %v, want a positive multiple of 20", desc.H)
	}
}

// DescriptionContent renders a RichText in place of the description string,
// as shadcn's AlertDialogDescription children with a link.
func TestRichDescription(t *testing.T) {
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			With(open, "Delete chat?", "ignored plain description", func() {
				button.Button("Delete", button.ButtonProps{Variant: button.Destructive})
			}, Props{Small: true, DescriptionContent: func() {
				ui.Text("This will permanently delete this chat conversation. View ")
				ui.Link("Settings", "").Style(s.Underline(true), s.UnderlineOffset(3))
				ui.Text(" delete any memories saved during this chat.")
			}})
		})
	}, 480, 400)
	tt.Advance(200 * time.Millisecond)
	if tt.HasText("ignored plain description") {
		t.Error("the description string was drawn despite DescriptionContent")
	}
	if !tt.HasText("Settings") {
		t.Fatal("the link run is not drawn")
	}
	panel, ok := tt.AccessByRole(ui.RoleDialog, "Delete chat?")
	if !ok {
		t.Fatal("the dialog is not drawn")
	}
	link, ok := tt.Find("Settings")
	if !ok {
		t.Fatal("the Settings link has no bounds")
	}
	if link.X <= panel.Bounds.X || link.X >= panel.Bounds.X+panel.Bounds.W {
		t.Errorf("the link is outside the panel: %v in %v", link, panel.Bounds)
	}
}

// The panel uses the popover surface (bg-popover), which differs from the
// page background in the dark appearance.
func TestDarkSurface(t *testing.T) {
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			AlertDialog(open, "Are you absolutely sure?",
				"This action cannot be undone.", func() {
					button.Button("Continue", button.ButtonProps{})
				})
		})
	}, 480, 400)
	tt.SetDark(true)
	tt.Advance(300 * time.Millisecond)
	panel, ok := tt.AccessByRole(ui.RoleDialog, "Are you absolutely sure?")
	if !ok {
		t.Fatal("the dialog is not drawn")
	}
	img := tt.Image()
	scale := float32(img.Bounds().Dx()) / 480
	b := panel.Bounds
	// A point in the top padding, clear of the rounded corners and text.
	px := img.RGBAAt(int((b.X+b.W/2)*scale), int((b.Y+8)*scale))
	got := s.RGB(px.R, px.G, px.B)
	if want := theme.Dark().Popover; !near(got, want) {
		t.Errorf("panel surface %v, want the dark popover %v", got, want)
	}
	if near(got, theme.Dark().Background) {
		t.Errorf("panel surface %v is the page background, want the popover", got)
	}
}

func near(a, b s.Color) bool {
	d := func(x, y uint8) bool {
		diff := int(x) - int(y)
		return diff >= -2 && diff <= 2
	}
	return d(a.R, b.R) && d(a.G, b.G) && d(a.B, b.B)
}
