// Package chat is the shadcn/ui AI Elements Chat layout container for MyGo:
// a structured conversation shell with header, scrollable body, and footer.
package chat

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

type Props struct {
	Height float32
	Width  float32
}

// Chat draws a bordered conversation frame containing header, body, and footer.
func Chat(p Props, content func()) ui.Element {
	tk := theme.TokensOf()
	attrs := []s.Attr{
		s.Radius(tk.Radius + 2), s.BorderWidth(1), s.Overflow(s.Clip),
		s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })),
		s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Background })),
	}
	if p.Height > 0 {
		attrs = append(attrs, s.Height(p.Height))
	} else {
		attrs = append(attrs, s.Height(s.Fill))
	}
	if p.Width > 0 {
		attrs = append(attrs, s.Width(p.Width))
	} else {
		attrs = append(attrs, s.Width(s.Fill))
	}
	e := ui.Column().Style(attrs...)
	e.Children(content)
	return e
}

// Header draws the chat top bar.
func Header(content func()) ui.Element {
	e := ui.Row().Style(
		s.Align(s.Center), s.Gap(8), s.Padding(10, 14), s.Width(s.Fill),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })),
	)
	e.Children(content)
	return e
}

// Body draws the growing scrollable message area.
func Body(content func()) ui.Element {
	e := ui.ScrollView().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill))
	e.Children(func() {
		ui.Column().Style(s.Gap(12), s.Padding(14), s.Width(s.Fill)).Children(content)
	})
	return e
}

// Footer draws the composer bar pinned at the bottom.
func Footer(content func()) ui.Element {
	e := ui.Column().Style(
		s.Gap(8), s.Padding(10, 14), s.Width(s.Fill),
		s.BorderWidth(1, 0, 0, 0),
		s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })),
	)
	e.Children(content)
	return e
}
