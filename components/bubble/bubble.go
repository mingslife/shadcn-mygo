// Package bubble is the shadcn/ui Bubble for MyGo: a chat balloon in the
// theme's surfaces, aligned to either side, with optional reaction chips.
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
	// Outline sits on the background with a border.
	Outline
	// Ghost draws the text alone, without a balloon.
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

// Props configures a balloon.
type Props struct {
	Variant Variant
	Align   Align
	// Reactions draws the emoji chips overlapping the balloon's foot.
	Reactions string
}

// Group stacks a conversation's bubbles, gap 8.
func Group(c *ui.Context, content func()) ui.Element {
	e := ui.Column(c).Gap(8).FillWidth()
	e.Children(content)
	return e
}

// Bubble draws one balloon holding text.
func Bubble(c *ui.Context, p Props, text string) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.Column(c).Gap(0).Shrink(1).MinWidth(0)
	if p.Align == End {
		e.AlignSelf(ui.End)
	} else {
		e.AlignSelf(ui.Start)
	}
	e.Children(func() {
		box := ui.Column(c).Radius(tk.Radius+4).Padding(8, 12).Shrink(1).MinWidth(0)
		fg := tk.Foreground
		switch p.Variant {
		case Default:
			box.Background(tk.Primary)
			fg = tk.PrimaryForeground
		case Secondary:
			box.Background(tk.Secondary)
			fg = tk.SecondaryForeground
		case Muted:
			box.Background(tk.Muted)
		case Outline:
			box.Background(tk.Background).Border(1, tk.Border)
		case Ghost:
			box.Radius(0).Padding(0)
		case Destructive:
			box.Background(tk.Destructive.Alpha(0.1))
			fg = tk.Destructive
		}
		if p.Align == End {
			box.AlignSelf(ui.End)
		}
		box.Children(func() {
			ui.Text(c, text).FontSize(14).LineHeight(1.625).TextColor(fg)
		})
		if p.Reactions != "" {
			chip := ui.Row(c).Center().Gap(4).Radius(999).Padding(2, 6).
				Background(tk.Muted).Border(3, tk.Background).
				MarginTop(-10).ZIndex(1).Shrink(0)
			if p.Align == End {
				chip.AlignSelf(ui.End).MarginEnd(12)
			} else {
				chip.AlignSelf(ui.Start).MarginStart(12)
			}
			chip.Children(func() {
				ui.Text(c, p.Reactions).SingleLine().FontSize(12).TextColor(tk.Foreground)
			})
		}
	})
	return e
}
