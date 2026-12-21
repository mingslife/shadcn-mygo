// Package sheet is the shadcn/ui Sheet (and Drawer) for MyGo: a panel that
// slides in from a window edge over a frosted backdrop.
package sheet

import (
	"time"

	s "github.com/egoist/mygo/style"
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

const (
	slideOffset   = 40
	slideDuration = 200 * time.Millisecond
)

// Slide draws the sheet while open is true; content builds its body.
func Slide(open *ui.Signal[bool], p Props, content func()) {
	size := p.Size
	if size == 0 {
		size = 384
	}
	modal.Show(open, slideDuration, func(panel ui.Element, away func() float32) {
		borderColor := theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })
		attrs := []s.Attr{
			s.Gap(16),
			s.Padding(24),
			s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Background })),
			s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
			s.FontSize(14),
			s.BorderColor(borderColor),
			ui.LiveOpacity(func() float32 { return 1 - away() }),
			ui.LivePose(func() s.Transform {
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
			}),
		}
		switch p.Side {
		case Left:
			attrs = append(attrs, s.Width(size), s.Height(s.Fill), s.AlignSelf(s.Start), s.BorderWidth(0, 1, 0, 0))
		case Top:
			attrs = append(attrs, s.Height(size), s.Width(s.Fill), s.AlignSelf(s.Start), s.BorderWidth(0, 0, 1, 0))
		case Bottom:
			attrs = append(attrs, s.Height(size), s.Width(s.Fill), s.AlignSelf(s.End), s.BorderWidth(1, 0, 0, 0))
		default:
			attrs = append(attrs, s.Width(size), s.Height(s.Fill), s.AlignSelf(s.End), s.BorderWidth(0, 0, 0, 1))
		}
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
			}).Style(s.Position(s.Absolute), s.Right(16), s.Top(16)).OnClick(func() {
				open.Set(false)
			})
		})
	})
}

// Header draws the title and description block.
func Header(title, description string) ui.Element {
	e := ui.Column().Style(s.Gap(6))
	e.Children(func() {
		if title != "" {
			ui.Text(title).Style(s.FontSize(18), s.FontWeight(600), s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })))
		}
		if description != "" {
			ui.Text(description).Style(s.FontSize(14), s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })))
		}
	})
	return e
}
