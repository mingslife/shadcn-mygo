// Package bubble is the shadcn/ui Bubble for MyGo: a chat balloon in the
// theme's surfaces, aligned to either side, with reaction chips anchored to
// its edge.
package bubble

import (
	s "github.com/egoist/mygo/style"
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
	// invoking OnClick when pressed.
	Interactive bool
	// OnClick runs when an interactive bubble is clicked; setting it implies
	// Interactive.
	OnClick func()
	// Href opens the url when the bubble is clicked, as render={<a>}; it
	// implies Interactive.
	Href string
}

// Group stacks a conversation's bubbles, gap 8.
func Group(content func()) ui.Element {
	e := ui.Column().Style(s.Gap(8), s.Width(s.Fill))
	e.Children(content)
	return e
}

// Bubble draws one balloon holding text.
func Bubble(p Props, text string) ui.Element {
	c := ui.Current()
	tk := theme.TokensOf()
	interactive := p.Interactive || p.OnClick != nil || p.Href != ""

	maxW := s.Percent(80)
	if p.Variant == Ghost {
		maxW = s.Percent(100)
	}
	alignSelf := s.Start
	if p.Align == End {
		alignSelf = s.End
	}
	e := ui.Column().Style(s.Gap(0), s.Shrink(1), s.MinWidth(0), s.MaxWidth(maxW), s.AlignSelf(alignSelf))
	e.Children(func() {
		build := ui.Column
		if interactive {
			build = ui.ButtonBase
		}

		fg := theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })
		attrs := []s.Attr{
			s.Radius(tk.Radius * 2.2), s.Padding(10, 12), s.Shrink(1), s.MinWidth(0),
			s.BorderWidth(1), s.BorderColor(s.Transparent),
		}
		if interactive {
			attrs = append(attrs, s.Cursor(s.CursorPointer))
		}
		if p.Align == End {
			attrs = append(attrs, s.AlignSelf(s.End))
		}

		var hoverBG s.Color
		switch p.Variant {
		case Default:
			attrs = append(attrs, s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Primary })))
			hoverBG = theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Primary.Alpha(0.8) })
			fg = theme.Adaptive(func(t *theme.Tokens) s.Color { return t.PrimaryForeground })
		case Secondary:
			attrs = append(attrs, s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Secondary })))
			hoverBG = theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Secondary.MixOklab(t.Foreground, 0.05) })
			fg = theme.Adaptive(func(t *theme.Tokens) s.Color { return t.SecondaryForeground })
		case Muted:
			attrs = append(attrs, s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Muted })))
			hoverBG = theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Muted.MixOklab(t.Foreground, 0.05) })
		case Tinted:
			attrs = append(attrs, s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color {
				_, pc, ph := theme.OKLCHOf(t.Primary)
				l := 0.93
				if t.Dark {
					l = 0.3
				}
				return theme.OKLCH(l, pc*0.4, ph)
			})))
			hoverBG = theme.Adaptive(func(t *theme.Tokens) s.Color {
				_, pc, ph := theme.OKLCHOf(t.Primary)
				l := 0.88
				if t.Dark {
					l = 0.35
				}
				return theme.OKLCH(l, pc*0.5, ph)
			})
		case Outline:
			attrs = append(attrs,
				s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Background })),
				s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })),
			)
			hoverBG = theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Muted })
		case Ghost:
			attrs = append(attrs, s.Radius(0), s.Padding(0))
			hoverBG = theme.Adaptive(func(t *theme.Tokens) s.Color {
				if t.Dark {
					return t.Muted.Alpha(0.5)
				}
				return t.Muted
			})
		case Destructive:
			attrs = append(attrs, s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color {
				a := float32(0.1)
				if t.Dark {
					a = 0.2
				}
				return theme.Over(t.Background, t.Destructive.Alpha(a))
			})))
			hoverBG = theme.Adaptive(func(t *theme.Tokens) s.Color {
				a := float32(0.2)
				if t.Dark {
					a = 0.3
				}
				return theme.Over(t.Background, t.Destructive.Alpha(a))
			})
			fg = theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Destructive })
		}
		if interactive {
			attrs = append(attrs, s.Hover(s.Background(hoverBG)))
		}

		box := build().Style(attrs...)
		if interactive {
			box.Label(text)
			box.OnClick(func() {
				if p.OnClick != nil {
					p.OnClick()
				}
				if p.Href != "" {
					c.OpenURL(p.Href)
				}
			})
		}
		box.Children(func() {
			if p.Content != nil {
				p.Content()
			} else if text != "" {
				ui.Text(text).Style(s.FontSize(14), s.LineHeight(1.625), s.TextColor(fg))
			}
		})

		if p.Reactions != "" || p.ReactionsContent != nil {
			chipAttrs := []s.Attr{
				s.Radius(999),
				s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Card })),
				s.Padding(3), s.Position(s.Absolute), s.ZIndex(1), s.NoShrink(true),
			}
			if p.ReactionsAlign == ReactionsStart {
				chipAttrs = append(chipAttrs, s.Left(12))
			} else {
				chipAttrs = append(chipAttrs, s.Right(12))
			}
			if p.ReactionsSide == Top {
				chipAttrs = append(chipAttrs, s.Top(0), s.TranslatePercent(0, -75))
			} else {
				chipAttrs = append(chipAttrs, s.Bottom(0), s.TranslatePercent(0, 75))
			}
			chip := ui.Row().Style(chipAttrs...)
			chip.Children(func() {
				pad := s.Padding(2, 6)
				if p.ReactionsContent != nil {
					pad = s.Padding(0)
				}
				inner := ui.Row().Style(
					s.Align(s.Center), s.Justify(s.Center), s.Gap(4), s.Radius(999),
					s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Muted })),
					pad,
				)
				inner.Children(func() {
					if p.ReactionsContent != nil {
						p.ReactionsContent()
					} else {
						ui.Text(p.Reactions).Style(
							s.SingleLine(true), s.FontSize(14),
							s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
						)
					}
				})
			})
		}
	})
	return e
}
