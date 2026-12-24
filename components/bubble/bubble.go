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
	// reporting a click through OnClick.
	Interactive bool
	// Href opens the url when the bubble is clicked, as render={<a>}; it
	// implies Interactive.
	Href string
	// OnClick runs when an interactive bubble is clicked.
	OnClick func()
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
	interactive := p.Interactive || p.Href != ""
	attrs := []s.Attr{s.Gap(0), s.Shrink(1), s.MinWidth(0), s.MaxWidth(s.Percent(80))}
	if p.Variant == Ghost {
		attrs = append(attrs, s.MaxWidth(s.Percent(100)))
	}
	if p.Align == End {
		attrs = append(attrs, s.AlignSelf(s.End))
	} else {
		attrs = append(attrs, s.AlignSelf(s.Start))
	}
	e := ui.Column().Style(attrs...)
	e.Children(func() {
		var box ui.Element
		if interactive {
			box = ui.ButtonBase()
		} else {
			box = ui.Column()
		}
		boxAttrs := []s.Attr{
			s.Radius(tk.Radius * 2.2), s.Padding(10, 12), s.Shrink(1), s.MinWidth(0),
			s.BorderWidth(1), s.BorderColor(s.Transparent),
		}
		if interactive {
			boxAttrs = append(boxAttrs, s.Cursor(s.CursorPointer),
				// [button,a]:focus-visible:border-ring ring-3 ring-ring/30
				s.FocusVisible(
					s.BorderColor(tk.Ring),
					s.Shadow(s.BoxShadow{Spread: 3, Color: theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Ring.Alpha(0.3) })}),
				),
			)
			if text != "" {
				box.Label(text)
			}
		}
		fg := theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })
		switch p.Variant {
		case Default:
			base := theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Primary })
			hover := theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Primary.Alpha(0.8) })
			boxAttrs = append(boxAttrs, s.Background(base))
			if interactive {
				boxAttrs = append(boxAttrs, s.Hover(s.Background(hover)))
			}
			fg = theme.Adaptive(func(t *theme.Tokens) s.Color { return t.PrimaryForeground })
		case Secondary:
			base := theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Secondary })
			hover := theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Secondary.MixOklab(t.Foreground, 0.05) })
			boxAttrs = append(boxAttrs, s.Background(base))
			if interactive {
				boxAttrs = append(boxAttrs, s.Hover(s.Background(hover)))
			}
			fg = theme.Adaptive(func(t *theme.Tokens) s.Color { return t.SecondaryForeground })
		case Muted:
			base := theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Muted })
			hover := theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Muted.MixOklab(t.Foreground, 0.05) })
			boxAttrs = append(boxAttrs, s.Background(base))
			if interactive {
				boxAttrs = append(boxAttrs, s.Hover(s.Background(hover)))
			}
		case Tinted:
			base := theme.Adaptive(func(t *theme.Tokens) s.Color {
				_, pc, ph := theme.OKLCHOf(t.Primary)
				if t.Dark {
					return theme.OKLCH(0.3, pc*0.4, ph)
				}
				return theme.OKLCH(0.93, pc*0.4, ph)
			})
			hover := theme.Adaptive(func(t *theme.Tokens) s.Color {
				_, pc, ph := theme.OKLCHOf(t.Primary)
				if t.Dark {
					return theme.OKLCH(0.35, pc*0.5, ph)
				}
				return theme.OKLCH(0.88, pc*0.5, ph)
			})
			boxAttrs = append(boxAttrs, s.Background(base))
			if interactive {
				boxAttrs = append(boxAttrs, s.Hover(s.Background(hover)))
			}
		case Outline:
			boxAttrs = append(boxAttrs,
				s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Background })),
				s.BorderColor(tk.Border),
			)
			if interactive {
				boxAttrs = append(boxAttrs, s.Hover(s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Muted }))))
			}
		case Ghost:
			boxAttrs = append(boxAttrs, s.Radius(0), s.Padding(0))
			if interactive {
				boxAttrs = append(boxAttrs, s.Hover(s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color {
					if t.Dark {
						return t.Muted.Alpha(0.5)
					}
					return t.Muted
				}))))
			}
		case Destructive:
			base := theme.Adaptive(func(t *theme.Tokens) s.Color {
				a := float32(0.1)
				if t.Dark {
					a = 0.2
				}
				return theme.Over(t.Background, t.Destructive.Alpha(a))
			})
			hover := theme.Adaptive(func(t *theme.Tokens) s.Color {
				a := float32(0.2)
				if t.Dark {
					a = 0.3
				}
				return theme.Over(t.Background, t.Destructive.Alpha(a))
			})
			boxAttrs = append(boxAttrs, s.Background(base))
			if interactive {
				boxAttrs = append(boxAttrs, s.Hover(s.Background(hover)))
			}
			fg = theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Destructive })
		}
		if p.Align == End {
			boxAttrs = append(boxAttrs, s.AlignSelf(s.End))
		}
		box.Style(boxAttrs...)
		if interactive {
			box.FocusRing(false)
		}
		box.Children(func() {
			if p.Content != nil {
				p.Content()
			} else if text != "" {
				ui.Text(text).Style(s.FontSize(14), s.LineHeight(1.625), s.TextColor(fg))
			}
		})
		if interactive {
			href := p.Href
			click := p.OnClick
			box.OnClick(func() {
				if href != "" {
					c.OpenURL(href)
				}
				if click != nil {
					click()
				}
			})
		}
		if p.Reactions != "" || p.ReactionsContent != nil {
			// cn-bubble-reactions: a muted pill with a 3 DIP card-colored
			// ring (a spread shadow, so it takes no layout), px-1.5 py-0.5
			// gap-1, p-0 when it holds buttons; anchored inside the edge
			// and shifted three quarters of its height past the side.
			chipAttrs := []s.Attr{
				s.Radius(999), s.Background(tk.Muted), s.TextColor(tk.Foreground),
				s.Align(s.Center), s.Justify(s.Center), s.Gap(4), s.FontSize(14),
				s.Position(s.Absolute), s.ZIndex(10), s.NoShrink(true),
				s.Shadow(s.BoxShadow{Spread: 3, Color: tk.Card}),
			}
			if p.ReactionsContent != nil {
				chipAttrs = append(chipAttrs, s.Padding(0))
			} else {
				chipAttrs = append(chipAttrs, s.Padding(2, 6))
			}
			if p.ReactionsAlign == ReactionsStart {
				chipAttrs = append(chipAttrs, s.InsetStart(12))
			} else {
				chipAttrs = append(chipAttrs, s.InsetEnd(12))
			}
			if p.ReactionsSide == Top {
				chipAttrs = append(chipAttrs, s.Top(0), s.TranslatePercent(0, -75))
			} else {
				chipAttrs = append(chipAttrs, s.Bottom(0), s.TranslatePercent(0, 75))
			}
			chip := ui.Row().Style(chipAttrs...)
			chip.Children(func() {
				if p.ReactionsContent != nil {
					p.ReactionsContent()
				} else {
					ui.Text(p.Reactions).Style(s.SingleLine(true), s.FontSize(14), s.FixedLineHeight(20), s.TextColor(tk.Foreground))
				}
			})
		}
	})
	return e
}
