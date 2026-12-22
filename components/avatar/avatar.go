// Package avatar is the shadcn/ui Avatar for MyGo: a circular image with a
// muted fallback showing initials when the image is absent, an optional
// status badge, and overlapping groups with a trailing count.
package avatar

import (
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
	BadgeColor ui.Color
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
func Avatar(c *ui.Context, p Props) ui.Element {
	tk := theme.TokensOf(c)
	box := boxOf(p.Size)
	ring := float32(0)
	if p.Ring {
		ring = 2
	}
	e := ui.Box(c).Size(box+2*ring, box+2*ring).Radius(999).Center().Shrink(0)
	if p.Ring {
		e.Background(tk.Background)
	}
	e.Children(func() {
		inner := ui.Box(c).Size(box, box).Radius(999).Clip().
			Background(tk.Muted).Center()
		inner.Children(func() {
			if p.Image != nil {
				ui.Image(c, p.Image).Size(box, box).Fit(ui.Cover)
			} else if p.Fallback != "" {
				fs := float32(14)
				if p.Size == Small {
					fs = 12
				}
				ui.Text(c, p.Fallback).FontSize(fs).TextColor(tk.MutedForeground)
			}
		})
		// The hairline over the picture, as after:border-border.
		inner.Draw(func(pt *ui.Painter, r ui.Rect) {
			pt.Stroke(ui.Rect{X: r.X + 0.5, Y: r.Y + 0.5, W: r.W - 1, H: r.H - 1},
				tk.Border, 999, 1)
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
			if fill == (ui.Color{}) {
				fill = tk.Primary
			}
			// The ring-2 background halo, drawn outside the dot.
			ui.Box(c).Size(b+4, b+4).Radius(999).Background(tk.Background).
				Center().Absolute().Right(-2).Bottom(-2).Children(func() {
				ui.Box(c).Size(b, b).Radius(999).Background(fill).Center().Children(func() {
					if p.BadgeIcon != nil && p.Size != Small {
						ui.Icon(c, p.BadgeIcon).FontSize(8).TextColor(tk.PrimaryForeground)
					}
				})
			})
		}
	})
	return e
}

// Group overlaps its members by 8 DIP, as AvatarGroup's -space-x-2. Give the
// members Ring: true for the background ring the group draws around them.
func Group(c *ui.Context, content func()) ui.Element {
	return ui.Row(c).Gap(-12).Center().Children(content)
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
func GroupCount(c *ui.Context, p CountProps) ui.Element {
	tk := theme.TokensOf(c)
	box := boxOf(p.Size)
	e := ui.Box(c).Size(box+4, box+4).Radius(999).Background(tk.Background).
		Center().Shrink(0)
	e.Children(func() {
		ui.Box(c).Size(box, box).Radius(999).Background(tk.Muted).Center().Children(func() {
			if p.Icon != nil {
				glyph := float32(16)
				switch p.Size {
				case Small:
					glyph = 12
				case Large, ExtraLarge:
					glyph = 20
				}
				ui.Icon(c, p.Icon).FontSize(glyph).TextColor(tk.MutedForeground)
			} else {
				ui.Text(c, p.Text).FontSize(14).TextColor(tk.MutedForeground)
			}
		})
	})
	return e
}