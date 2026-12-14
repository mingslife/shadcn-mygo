// Package sheet is the shadcn/ui Sheet (and Drawer) for MyGo: a panel that
// slides in from a window edge over a frosted backdrop.
package sheet

import (
	"time"

	"github.com/egoist/mygo/ui"
	btn "github.com/mingslife/shadcn-mygo/components/button"
	"github.com/mingslife/shadcn-mygo/components/internal/modal"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Side is the edge the panel slides in from.
type Side int

const (
	Right Side = iota
	Left
	Top
	Bottom
)

type Props struct {
	// Side picks the edge; Right by default.
	Side Side
	// Size is the panel's width (Right/Left) or height (Top/Bottom) in DIPs.
	Size float32
	// Title names the panel for assistive technology.
	Title string
	// HideClose drops the top-right close button, as showCloseButton={false}
	// does in shadcn.
	HideClose bool
}

var xIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M18 6 6 18"/><path d="m6 6 12 12"/></svg>`))

// slideOffset is shadcn's 2.5rem: the panel steps in from its edge rather than
// from off the window. The slide takes 200 ms, as cn-sheet-content's duration.
const (
	slideOffset   = 40
	slideDuration = 200 * time.Millisecond
)

// Slide draws the sheet while *open; content builds its body. The panel slides
// in from its edge and fades, and slides out again when the flag clears, as
// shadcn's cn-sheet-content and cn-sheet-overlay.
func Slide(c *ui.Context, open *bool, p Props, content func()) ui.Element {
	tk := theme.TokensOf(c)
	size := p.Size
	if size == 0 {
		size = 384
	}
	return modal.Show(c, open, slideDuration, func(panel ui.Element, away float32) {
		panel.Gap(16).Padding(24).Background(tk.Background).
			TextColor(tk.Foreground).FontSize(14)
		switch p.Side {
		case Left:
			panel.Width(size).FillHeight().AlignSelf(ui.Start).
				BorderWidth(0, 1, 0, 0).BorderColor(tk.Border)
		case Top:
			panel.Height(size).FillWidth().AlignSelf(ui.Start).
				BorderWidth(0, 0, 1, 0).BorderColor(tk.Border)
		case Bottom:
			panel.Height(size).FillWidth().AlignSelf(ui.End).
				BorderWidth(1, 0, 0, 0).BorderColor(tk.Border)
		default:
			panel.Width(size).FillHeight().AlignSelf(ui.End).
				BorderWidth(0, 0, 0, 1).BorderColor(tk.Border)
		}
		// away runs from 1 to 0 as the panel comes in, and back to 1 as it
		// goes: a step off its edge and clear at either end.
		panel.Opacity(1 - away)
		switch p.Side {
		case Left:
			panel.Translate(-away*slideOffset, 0)
		case Top:
			panel.Translate(0, -away*slideOffset)
		case Bottom:
			panel.Translate(0, away*slideOffset)
		default:
			panel.Translate(away*slideOffset, 0)
		}
		if p.Title != "" {
			panel.Label(p.Title)
		}
		panel.Children(func() {
			content()
			if p.HideClose {
				return
			}
			if btn.Button(c, "", btn.ButtonProps{
				Variant: btn.Ghost,
				Size:    btn.SizeIconSM,
				Icon:    xIcon,
				Title:   "Close",
			}).Absolute().Right(16).Top(16).Clicked() {
				*open = false
			}
		})
	})
}

// Header draws the title and description block.
func Header(c *ui.Context, title, description string) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.Column(c).Gap(6)
	e.Children(func() {
		if title != "" {
			ui.Text(c, title).FontSize(18).FontWeight(600).TextColor(tk.Foreground)
		}
		if description != "" {
			ui.Text(c, description).FontSize(14).TextColor(tk.MutedForeground)
		}
	})
	return e
}
