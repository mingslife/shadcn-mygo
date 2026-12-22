// Package avatar is the shadcn/ui Avatar for MyGo: a circular image with a
// muted fallback showing initials when the image is absent, an optional
// status badge, and overlapping groups with a trailing count.
package avatar

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

type Size int

const (
	Default Size = iota
	Small
	Large
	ExtraLarge
)

type Props struct {
	// Size picks the circle: 32 (default), 24 (Small), 40 (Large), or 48 (ExtraLarge).
	Size Size
	// Image draws a picture (a *ui.Bitmap or *ui.SVG) filling the circle.
	Image ui.ImageSource
	// Fallback shows centered initials when Image is nil.
	Fallback string
	// Badge draws the status dot at the bottom right, as AvatarBadge.
	Badge bool
	// BadgeIcon draws inside the badge; Small hides it, as the docs.
	BadgeIcon *ui.SVG
	// BadgeColor overrides the badge fill; the zero color is primary.
	BadgeColor style.Color
	// Ring draws the 2px background ring AvatarGroup puts around its
	// members; give it to every member of a Group.
	Ring bool
}

func boxOf(s Size) float32 {
	switch s {
	case Small:
		return 24
	case Large:
		return 40
	case ExtraLarge:
		return 48
	}
	return 32
}

// Avatar draws the circle.
func Avatar(p Props) ui.Element {
	tk := theme.TokensOf()
	box := boxOf(p.Size)
	ring := float32(0)
	if p.Ring {
		ring = 2
	}
	attrs := []style.Attr{
		style.Width(box + 2*ring),
		style.Height(box + 2*ring),
		style.Radius(999),
		style.Align(style.Center),
		style.Justify(style.Center),
		style.NoShrink(true),
	}
	if p.Ring {
		attrs = append(attrs, style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Background })))
	}
	e := ui.Box().Style(attrs...)
	e.Children(func() {
		inner := ui.Box().Style(
			style.Width(box),
			style.Height(box),
			style.Radius(999),
			style.Overflow(style.Clip),
			style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Muted })),
			style.Align(style.Center),
			style.Justify(style.Center),
		)
		inner.Children(func() {
			if p.Image != nil {
				ui.Image(func() ui.ImageSource { return p.Image }).Fit(ui.Cover).Style(style.Width(box), style.Height(box))
			} else if p.Fallback != "" {
				fs := float32(14)
				if p.Size == Small {
					fs = 12
				}
				ui.Text(p.Fallback).Style(
					style.FontSize(fs),
					style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.MutedForeground })),
				)
			}
		})
		// The hairline over the picture, as after:border-border.
		inner.Draw(func(pt *ui.Painter, r ui.Rect) {
			pt.Border(ui.Rect{X: r.X + 0.5, Y: r.Y + 0.5, W: r.W - 1, H: r.H - 1},
				tk.Border, 1, 999)
		})
		if p.Badge {
			b := float32(10)
			switch p.Size {
			case Small:
				b = 8
			case Large, ExtraLarge:
				b = 12
			}
			fill := p.BadgeColor
			if fill == (style.Color{}) {
				fill = theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Primary })
			}
			// The ring-2 background halo, drawn outside the dot.
			ui.Box().Style(
				style.Width(b+4),
				style.Height(b+4),
				style.Radius(999),
				style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Background })),
				style.Align(style.Center),
				style.Justify(style.Center),
				style.Position(style.Absolute),
				style.Right(-2),
				style.Bottom(-2),
			).Children(func() {
				ui.Box().Style(
					style.Width(b),
					style.Height(b),
					style.Radius(999),
					style.Background(fill),
					style.Align(style.Center),
					style.Justify(style.Center),
				).Children(func() {
					if p.BadgeIcon != nil && p.Size != Small {
						ui.Icon(p.BadgeIcon).Style(
							style.FontSize(8),
							style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.PrimaryForeground })),
						)
					}
				})
			})
		}
	})
	return e
}

// Group overlaps its members by 8 DIP, as AvatarGroup's -space-x-2. Give the
// members Ring: true for the background ring the group draws around them.
func Group(content func()) ui.Element {
	return ui.Row().Style(style.Gap(-12), style.Align(style.Center), style.Justify(style.Center)).Children(content)
}

// CountProps configures GroupCount.
type CountProps struct {
	// Text shows centered, as "+3".
	Text string
	// Icon draws instead of Text, as a plus glyph.
	Icon *ui.SVG
	// Size matches the group's avatars.
	Size Size
}

// GroupCount draws the trailing count circle of a group, ringed like its
// members, as AvatarGroupCount.
func GroupCount(p CountProps) ui.Element {
	box := boxOf(p.Size)
	e := ui.Box().Style(
		style.Width(box+4),
		style.Height(box+4),
		style.Radius(999),
		style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Background })),
		style.Align(style.Center),
		style.Justify(style.Center),
		style.NoShrink(true),
	)
	e.Children(func() {
		ui.Box().Style(
			style.Width(box),
			style.Height(box),
			style.Radius(999),
			style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Muted })),
			style.Align(style.Center),
			style.Justify(style.Center),
		).Children(func() {
			if p.Icon != nil {
				glyph := float32(16)
				switch p.Size {
				case Small:
					glyph = 12
				case Large, ExtraLarge:
					glyph = 20
				}
				ui.Icon(p.Icon).Style(
					style.FontSize(glyph),
					style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.MutedForeground })),
				)
			} else {
				ui.Text(p.Text).Style(
					style.FontSize(14),
					style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.MutedForeground })),
				)
			}
		})
	})
	return e
}
