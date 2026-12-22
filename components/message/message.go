// Package message is the shadcn/ui Message for MyGo: a chat row of an
// avatar and a column of bubbles with a header and footer, aligned to
// either side.
package message

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Align picks the side the row reads from.
type Align int

const (
	// Start puts the avatar at the start, as the other side's messages.
	Start Align = iota
	// End reverses the row, as one's own messages.
	End
)

// Group stacks the conversation's rows, gap 8.
func Group(c *ui.Context, content func()) ui.Element {
	e := ui.Column(c).Gap(8).FillWidth()
	e.Children(content)
	return e
}

// Message draws one row: the avatar slot and the content column, reversed
// for End. A nil avatar leaves no slot; an empty AvatarWith reserves the
// space, as <MessageAvatar /> with no child keeps grouped rows aligned.
func Message(c *ui.Context, a Align, avatar func(), content func()) ui.Element {
	e := ui.Row(c).Gap(8).FillWidth()
	e.Children(func() {
		if a == End {
			ui.Column(c).Grow(1).MinWidth(0).Children(content)
			if avatar != nil {
				avatar()
			}
			return
		}
		if avatar != nil {
			avatar()
		}
		ui.Column(c).Grow(1).MinWidth(0).Children(content)
	})
	return e
}

// Avatar draws the round muted initials beside the row's foot.
func Avatar(c *ui.Context, initials string) ui.Element {
	return AvatarWith(c, AvatarProps{Fallback: initials})
}

// AvatarProps configures AvatarWith.
type AvatarProps struct {
	// Image fills the circle with a portrait, as AvatarImage.
	Image ui.ImageSource
	// Fallback shows centered initials while Image is nil, as AvatarFallback.
	Fallback string
}

// AvatarWith is Avatar with a portrait, as the MessageAvatar slot holding an
// Avatar.
func AvatarWith(c *ui.Context, p AvatarProps) ui.Element {
	tk := theme.TokensOf(c)
	if p.Image == nil && p.Fallback == "" {
		// An empty slot reserves the avatar's space without drawing it,
		// keeping grouped rows aligned with the one that has the avatar.
		return ui.Box(c).Size(32, 32).Shrink(0)
	}
	e := ui.Row(c).Size(32, 32).Center().Radius(999).
		Background(tk.Muted).Shrink(0).AlignSelf(ui.End)
	if p.Image != nil {
		e.Clip()
	}
	e.Children(func() {
		if p.Image != nil {
			ui.Image(c, p.Image).Size(32, 32).Fit(ui.Cover).Grayscale()
			return
		}
		ui.Text(c, p.Fallback).SingleLine().FontSize(12).FontWeight(500).
			TextColor(tk.MutedForeground)
	})
	return e
}

// Content stacks the row's bubbles, header and footer, gap 10, aligned to
// the row's side.
func Content(c *ui.Context, a Align, content func()) ui.Element {
	e := ui.Column(c).Gap(10).FillWidth()
	if a == End {
		e.AlignItems(ui.End)
	}
	e.Children(content)
	return e
}

// Header draws the small muted line above the bubbles, as a name and time.
func Header(c *ui.Context, text string) ui.Element {
	return line(c, text)
}

// Footer draws the small muted line below the bubbles, as a status.
func Footer(c *ui.Context, text string) ui.Element {
	return line(c, text)
}

// FooterWith draws the footer with custom content, as message actions: copy,
// retry or feedback buttons beside a status.
func FooterWith(c *ui.Context, content func()) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.Row(c).AlignItems(ui.Center).Gap(4).PaddingX(12).
		FontSize(12).FontWeight(500).TextColor(tk.MutedForeground)
	e.Children(content)
	return e
}

func line(c *ui.Context, text string) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.Row(c).PaddingX(12)
	e.Children(func() {
		ui.Text(c, text).SingleLine().FontSize(12).FontWeight(500).
			TextColor(tk.MutedForeground)
	})
	return e
}
