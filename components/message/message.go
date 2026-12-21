// Package message is the shadcn/ui Message for MyGo: a chat row of an
// avatar and a column of bubbles with a header and footer, aligned to
// either side.
package message

import (
	s "github.com/egoist/mygo/style"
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
func Group(content func()) ui.Element {
	e := ui.Column().Style(s.Gap(8), s.Width(s.Fill))
	e.Children(content)
	return e
}

// Message draws one row: the avatar (nil for none) and the content column,
// reversed for End.
func Message(a Align, avatar func(), content func()) ui.Element {
	e := ui.Row().Style(s.Gap(8), s.Width(s.Fill))
	e.Children(func() {
		if a == End {
			ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(content)
			if avatar != nil {
				avatar()
			}
			return
		}
		if avatar != nil {
			avatar()
		}
		ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(content)
	})
	return e
}

// Avatar draws the round muted initials beside the row's foot.
func Avatar(initials string) ui.Element {
	e := ui.Row().Style(
		s.Width(32), s.Height(32), s.Align(s.Center), s.Justify(s.Center), s.Radius(999),
		s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Muted })),
		s.NoShrink(true), s.AlignSelf(s.End),
	)
	e.Children(func() {
		ui.Text(initials).Style(
			s.SingleLine(true), s.FontSize(12), s.FontWeight(500),
			s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
		)
	})
	return e
}

// Content stacks the row's bubbles, header and footer, gap 10, aligned to
// the row's side.
func Content(a Align, content func()) ui.Element {
	attrs := []s.Attr{s.Gap(10), s.Width(s.Fill)}
	if a == End {
		attrs = append(attrs, s.Align(s.End))
	}
	e := ui.Column().Style(attrs...)
	e.Children(content)
	return e
}

// Header draws the small muted line above the bubbles, as a name and time.
func Header(text string) ui.Element {
	return line(text)
}

// Footer draws the small muted line below the bubbles, as a status.
func Footer(text string) ui.Element {
	return line(text)
}

func line(text string) ui.Element {
	e := ui.Row().Style(s.Padding(0, 12, 0, 12))
	e.Children(func() {
		ui.Text(text).Style(
			s.SingleLine(true), s.FontSize(12), s.FontWeight(500),
			s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
		)
	})
	return e
}
