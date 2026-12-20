// Package bubble is the shadcn/ui Bubble for MyGo: a chat balloon in the
// theme's surfaces, aligned to either side, with reaction chips anchored to
// its edge.
package bubble

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Variant picks the balloon's surface.
type Variant int

const (
	// Default fills with primary, as the sender's own message.
	Default Variant = iota
	// Secondary fills with the neutral secondary surface.
	Secondary
	// Muted fills with the muted surface, as the other side's message.
	Muted
	// Tinted fills with a soft tint derived from primary.
	Tinted
	// Outline sits on the background with a border.
	Outline
	// Ghost draws the content alone, unframed and full width.
	Ghost
	// Destructive tints with the destructive color.
	Destructive
)

// Align picks the side the balloon sits on.
type Align int

const (
	// Start is the left (the right under RTL).
	Start Align = iota
	// End is the trailing side, as one's own messages.
	End
)

// ReactionsAlign picks the vertical edge the reactions anchor to; the zero
// value anchors to the end, as the official default.
type ReactionsAlign int

const (
	// ReactionsEnd anchors the reactions to the trailing edge (right-3).
	ReactionsEnd ReactionsAlign = iota
	// ReactionsStart anchors the reactions to the leading edge (left-3).
	ReactionsStart
)

// Side picks the edge the reactions anchor to.
type Side int

const (
	// Bottom overlaps the balloon's foot, the default.
	Bottom Side = iota
	// Top overlaps the balloon's upper edge.
	Top
)

// Props configures a balloon.
type Props struct {
	Variant Variant
	Align   Align
	// Reactions draws the emoji row overlapping the balloon's edge, as
	// "👍 🔥 +2".
	Reactions string
	// ReactionsContent builds custom reaction content (quick action buttons,
	// a tooltip or popover trigger) in place of the emoji row.
	ReactionsContent func()
	// ReactionsSide anchors the reactions to the top or bottom edge.
	ReactionsSide Side
	// ReactionsAlign anchors the reactions to the start or end edge.
	ReactionsAlign ReactionsAlign
	// Content builds custom content in place of the text, as composing
	// BubbleContent children (a collapsible, say).
	Content func()
	// Interactive renders the content as a button: focusable, hovered and
	// reporting a click through Bubble's second result.
	Interactive bool
	// Href opens the url when the bubble is clicked, as render={<a>}; it
	// implies Interactive.
	Href string
}

// Group stacks a conversation's bubbles, gap 8.
func Group(c *ui.Context, content func()) ui.Element {
	e := ui.Column(c).Gap(8).FillWidth()
	e.Children(content)
	return e
}

// Bubble draws one balloon holding text; clicked reports the press of an
// interactive bubble.
func Bubble(c *ui.Context, p Props, text string) (ui.Element, bool) {
	tk := theme.TokensOf(c)
	interactive := p.Interactive || p.Href != ""
	e := ui.Column(c).Gap(0).Shrink(1).MinWidth(0).MaxWidthPercent(80)
	if p.Variant == Ghost {
		e.MaxWidthPercent(100)
	}
	if p.Align == End {
		e.AlignSelf(ui.End)
	} else {
		e.AlignSelf(ui.Start)
	}
	clicked := false
	e.Children(func() {
		build := ui.Column
		if interactive {
			build = ui.ButtonBase
		}
		box := build(c).Radius(tk.Radius * 2.2).Padding(10, 12).Shrink(1).MinWidth(0).
			Border(1, ui.Transparent)
		if interactive {
			box.Cursor(ui.CursorPointer).Label(text)
		}
		fg := tk.Foreground
		hovered := interactive && box.Hovered()
		_, pc, ph := theme.OKLCHOf(tk.Primary)
		switch p.Variant {
		case Default:
			bg := tk.Primary
			if hovered {
				bg = tk.Primary.Alpha(0.8)
			}
			box.Background(bg)
			fg = tk.PrimaryForeground
		case Secondary:
			bg := tk.Secondary
			if hovered {
				bg = tk.Secondary.MixOklab(tk.Foreground, 0.05)
			}
			box.Background(bg)
			fg = tk.SecondaryForeground
		case Muted:
			bg := tk.Muted
			if hovered {
				bg = tk.Muted.MixOklab(tk.Foreground, 0.05)
			}
			box.Background(bg)
		case Tinted:
			l, ca := 0.93, 0.4
			if tk.Dark {
				l, ca = 0.3, 0.4
			}
			bg := theme.OKLCH(l, pc*ca, ph)
			if hovered {
				hl, hc := 0.88, 0.5
				if tk.Dark {
					hl, hc = 0.35, 0.5
				}
				bg = theme.OKLCH(hl, pc*hc, ph)
			}
			box.Background(bg)
		case Outline:
			bg := tk.Background
			if hovered {
				bg = tk.Muted
			}
			box.Background(bg).Border(1, tk.Border)
		case Ghost:
			box.Radius(0).Padding(0)
			if hovered {
				bg := tk.Muted
				if tk.Dark {
					bg = tk.Muted.Alpha(0.5)
				}
				box.Background(bg)
			}
		case Destructive:
			a := float32(0.1)
			if tk.Dark {
				a = 0.2
			}
			if hovered {
				a += 0.1
			}
			box.Background(theme.Over(tk.Background, tk.Destructive.Alpha(a)))
			fg = tk.Destructive
		}
		if p.Align == End {
			box.AlignSelf(ui.End)
		}
		box.Children(func() {
			if p.Content != nil {
				p.Content()
			} else if text != "" {
				ui.Text(c, text).FontSize(14).LineHeight(1.625).TextColor(fg)
			}
		})
		if interactive {
			clicked = box.Clicked()
			if clicked && p.Href != "" {
				c.OpenURL(p.Href)
			}
		}
		if p.Reactions != "" || p.ReactionsContent != nil {
			// The chip overlaps the edge: ring-3 card around a muted pill,
			// shifted three quarters of its height past the side.
			chip := ui.Row(c).Radius(999).Background(tk.Card).Padding(3).
				Absolute().ZIndex(1).Shrink(0)
			if p.ReactionsAlign == ReactionsStart {
				chip.Left(12)
			} else {
				chip.Right(12)
			}
			if p.ReactionsSide == Top {
				chip.Top(0).TranslatePercent(0, -75)
			} else {
				chip.Bottom(0).TranslatePercent(0, 75)
			}
			chip.Children(func() {
				inner := ui.Row(c).Center().Gap(4).Radius(999).Background(tk.Muted).
					Padding(2, 6)
				if p.ReactionsContent != nil {
					inner.Padding(0)
				}
				inner.Children(func() {
					if p.ReactionsContent != nil {
						p.ReactionsContent()
					} else {
						ui.Text(c, p.Reactions).SingleLine().FontSize(14).TextColor(tk.Foreground)
					}
				})
			})
		}
	})
	return e, clicked
}