// Package kbd is the shadcn/ui Kbd for MyGo: a key cap in a muted box, and a
// group of them for a combination like ⌘K.
package kbd

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Kbd draws the key cap.
func Kbd(label string) ui.Element {
	e := ui.Row().Style(
		s.Align(s.Center), s.Justify(s.Center), s.Height(20), s.MinWidth(20),
		s.Padding(0, 4, 0, 4), s.Radius(2),
		s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Muted })),
		s.NoShrink(true),
	)
	e.Children(func() {
		ui.Text(label).Style(
			s.SingleLine(true), s.FontSize(12), s.FontWeight(500),
			s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
		)
	})
	return e
}

// Group draws the caps of a combination side by side, gap 4.
func Group(keys ...string) ui.Element {
	e := ui.Row().Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(4))
	e.Children(func() {
		for _, k := range keys {
			Kbd(k)
		}
	})
	return e
}
