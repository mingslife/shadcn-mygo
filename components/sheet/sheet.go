// Package sheet is the shadcn/ui Sheet for MyGo: a panel that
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
	// Zero uses 75% of the window width (capped at 384 from 640 DIPs up)
	// for Left/Right, or 384 DIPs for Top/Bottom. Sizes are capped to the window.
	Size float32
	// Title names the panel for assistive technology.
	Title string
	// HideClose drops the top-end close button, as showCloseButton={false}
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
	return slide(c, open, p, false, content)
}

// SlideUnpadded is Slide without panel padding, for separately padded headers,
// bodies and footers. Slide retains its original 24 DIP padding.
func SlideUnpadded(c *ui.Context, open *bool, p Props, content func()) ui.Element {
	return slide(c, open, p, true, content)
}

func slide(c *ui.Context, open *bool, p Props, unpadded bool, content func()) ui.Element {
	tk := theme.TokensOf(c)
	width, height := c.Size()
	left, right := ui.Start, ui.End
	if c.Direction() == ui.RightToLeft {
		left, right = ui.End, ui.Start
	}
	size := p.Size
	if size <= 0 {
		if p.Side == Top || p.Side == Bottom {
			size = 384
		} else {
			size = width * 0.75
			if width >= 640 {
				size = min(size, 384)
			}
		}
	}
	return modal.Show(c, open, slideDuration, func(panel ui.Element, away float32) {
		panel.Gap(16).Background(tk.Popover).
			TextColor(tk.Foreground).FontSize(14)
		if !unpadded {
			panel.Padding(24)
		}
		switch p.Side {
		case Left:
			panel.Width(min(size, width)).FillHeight().AlignSelf(left).
				BorderWidth(0, 1, 0, 0).BorderColor(tk.Border)
		case Top:
			panel.Absolute().Top(0).Left(0).Height(min(size, height)).FillWidth().
				BorderWidth(0, 0, 1, 0).BorderColor(tk.Border)
		case Bottom:
			panel.Absolute().Bottom(0).Left(0).Height(min(size, height)).FillWidth().
				BorderWidth(1, 0, 0, 0).BorderColor(tk.Border)
		default:
			panel.Width(min(size, width)).FillHeight().AlignSelf(right).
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
			}).Absolute().End(12).Top(12).Clicked() {
				*open = false
				c.Invalidate()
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
