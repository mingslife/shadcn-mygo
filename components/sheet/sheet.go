// Package sheet is the shadcn/ui Sheet for MyGo: a panel that
// slides in from a window edge over a frosted backdrop.
package sheet

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	btn "github.com/mingslife/shadcn-mygo/components/button"
	"github.com/mingslife/shadcn-mygo/components/direction"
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

// Slide draws the sheet while open is true; content builds its body. The panel
// slides in from its edge and fades, and slides out again when the signal
// clears, as shadcn's cn-sheet-content and cn-sheet-overlay.
func Slide(open *ui.Signal[bool], p Props, content func()) {
	slide(open, p, false, content)
}

// SlideUnpadded is Slide without panel padding, for separately padded headers,
// bodies and footers. Slide retains its original 24 DIP padding.
func SlideUnpadded(open *ui.Signal[bool], p Props, content func()) {
	slide(open, p, true, content)
}

func slide(open *ui.Signal[bool], p Props, unpadded bool, content func()) {
	c := ui.Current()
	sz := c.Size()
	// size is the panel's extent along its axis, capped to the window as it is
	// laid out.
	sizeFn := func() float32 {
		size := p.Size
		if size <= 0 {
			if p.Side == Top || p.Side == Bottom {
				size = 384
			} else {
				width := sz.Get().Width
				size = width * 0.75
				if width >= 640 {
					size = min(size, 384)
				}
			}
		}
		dim := sz.Get().Width
		if p.Side == Top || p.Side == Bottom {
			dim = sz.Get().Height
		}
		return min(size, dim)
	}
	modal.Show(open, slideDuration, func(panel ui.Element, away func() float32) {
		// Side names a physical edge, while AlignSelf is logical: swap it right
		// to left.
		left, right := s.Start, s.End
		if direction.RTL() {
			left, right = s.End, s.Start
		}
		attrs := []s.Attr{
			s.Gap(16),
			s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Popover })),
			s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
			s.FontSize(14),
			ui.LiveOpacity(func() float32 { return 1 - away() }),
		}
		if !unpadded {
			attrs = append(attrs, s.Padding(24))
		}
		// away runs from 1 to 0 as the panel comes in, and back to 1 as it
		// goes: a step off its edge and clear at either end.
		pose := func() s.Transform {
			a := away()
			switch p.Side {
			case Left:
				return s.Transform{X: -a * slideOffset}
			case Top:
				return s.Transform{Y: -a * slideOffset}
			case Bottom:
				return s.Transform{Y: a * slideOffset}
			default:
				return s.Transform{X: a * slideOffset}
			}
		}
		attrs = append(attrs, ui.LivePose(pose))
		switch p.Side {
		case Left:
			attrs = append(attrs,
				s.Width(func() s.Length { return s.Px(sizeFn()) }),
				s.Height(s.Fill),
				s.AlignSelf(left),
				s.BorderWidth(0, 1, 0, 0),
			)
		case Top:
			attrs = append(attrs,
				s.Position(s.Absolute), s.Top(0), s.Left(0),
				s.Height(func() s.Length { return s.Px(sizeFn()) }),
				s.Width(s.Fill),
				s.BorderWidth(0, 0, 1, 0),
			)
		case Bottom:
			attrs = append(attrs,
				s.Position(s.Absolute), s.Bottom(0), s.Left(0),
				s.Height(func() s.Length { return s.Px(sizeFn()) }),
				s.Width(s.Fill),
				s.BorderWidth(1, 0, 0, 0),
			)
		default:
			attrs = append(attrs,
				s.Width(func() s.Length { return s.Px(sizeFn()) }),
				s.Height(s.Fill),
				s.AlignSelf(right),
				s.BorderWidth(0, 0, 0, 1),
			)
		}
		attrs = append(attrs, s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })))
		panel.Style(attrs...)
		if p.Title != "" {
			panel.Label(p.Title)
		}
		panel.Children(func() {
			content()
			if p.HideClose {
				return
			}
			btn.Button("", btn.ButtonProps{
				Variant: btn.Ghost,
				Size:    btn.SizeIconSM,
				Icon:    xIcon,
				Title:   "Close",
			}).Style(s.Position(s.Absolute), s.InsetEnd(12), s.Top(12)).OnClick(func() {
				open.Set(false)
			})
		})
	})
}

// Header draws the title and description block.
func Header(title, description string) ui.Element {
	tk := theme.TokensOf()
	e := ui.Column().Style(s.Gap(6))
	e.Children(func() {
		if title != "" {
			ui.Text(title).Style(s.FontSize(18), s.FontWeight(600), s.TextColor(tk.Foreground))
		}
		if description != "" {
			ui.Text(description).Style(s.FontSize(14), s.TextColor(tk.MutedForeground))
		}
	})
	return e
}
