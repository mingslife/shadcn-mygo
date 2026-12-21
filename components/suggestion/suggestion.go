// Package suggestion is the shadcn/ui AI Elements Suggestion component for
// MyGo: quick-reply suggestion pills arranged in a wrapping row.
package suggestion

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Suggestions lays out suggestion pills in a wrapping row.
func Suggestions(content func()) ui.Element {
	e := ui.Row().Style(s.Gap(8), s.Wrap(true), s.Width(s.Fill))
	e.Children(content)
	return e
}

// Suggestion draws a single rounded prompt suggestion pill.
func Suggestion(label string, onClick func()) ui.Element {
	e := ui.Row().Style(
		s.Padding(6, 14), s.Radius(999), s.BorderWidth(1),
		s.Align(s.Center), s.Cursor(s.CursorPointer), s.NoShrink(true),
		s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Background })),
		s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })),
		s.Hover(s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Accent }))),
	)
	e.Children(func() {
		ui.Text(label).Style(
			s.FontSize(13), s.SingleLine(true),
			s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
		)
	})
	if onClick != nil {
		e.OnClick(onClick)
	}
	return e
}
