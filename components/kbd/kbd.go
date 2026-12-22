// Package kbd is the shadcn/ui Kbd for MyGo: a key cap in a muted box, and a
// group of them for a combination like ⌘K.
package kbd

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Props configures the key cap.
type Props struct {
	// InTooltip dresses the cap for a tooltip: a translucent background and
	// the tooltip's own text color, as in-data-[slot=tooltip-content].
	InTooltip bool
}

// Kbd draws the key cap.
func Kbd(label string) ui.Element {
	return KbdWith(label, Props{})
}

// KbdWith is Kbd with Props.
func KbdWith(label string, p Props) ui.Element {
	tk := theme.TokensOf()
	bg := theme.Adaptive(func(t *theme.Tokens) s.Color {
		if p.InTooltip {
			if t.Dark {
				return t.Background.Alpha(0.1)
			}
			return t.Background.Alpha(0.2)
		}
		return t.Muted
	})
	fg := theme.Adaptive(func(t *theme.Tokens) s.Color {
		if p.InTooltip {
			return t.Background
		}
		return t.MutedForeground
	})
	e := ui.Row().Style(
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Height(20),
		s.MinWidth(20),
		s.Padding(0, 4, 0, 4),
		s.Radius(tk.Radius-4),
		s.Background(bg),
		s.NoShrink(true),
	)
	e.Children(func() {
		ui.Text(label).Style(s.SingleLine(true), s.FontSize(12), s.FontWeight(500), s.TextColor(fg))
	})
	return e
}

// Group draws the caps of a combination side by side, gap 4; build Kbd and
// any separators (a "+") inside content.
func Group(content func()) ui.Element {
	e := ui.Row().Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(4))
	e.Children(content)
	return e
}
