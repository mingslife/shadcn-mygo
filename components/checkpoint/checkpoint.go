// Package checkpoint is the shadcn/ui AI Elements Checkpoint component for
// MyGo: an inline timeline divider marking a restorable conversation state.
package checkpoint

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	btn "github.com/mingslife/shadcn-mygo/components/button"
	"github.com/mingslife/shadcn-mygo/theme"
)

type Props struct {
	Label string
	Icon  *ui.SVG
}

var bookmarkIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m19 21-7-4-7 4V5a2 2 0 0 1 2-2h10a2 2 0 0 1 2 2v16z"/></svg>`))

// Checkpoint draws a horizontal rule with an icon, label, and optional actions.
func Checkpoint(p Props, actions ...func()) ui.Element {
	ic := p.Icon
	if ic == nil {
		ic = bookmarkIcon
	}
	e := ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Width(s.Fill), s.Padding(4, 0))
	e.Children(func() {
		ui.Icon(ic).Style(s.FontSize(14), s.NoShrink(true), s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })))
		if p.Label != "" {
			ui.Text(p.Label).Style(s.FontSize(12), s.SingleLine(true), s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })))
		}
		ui.Box().Style(
			s.Grow(1), s.Height(1),
			s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })),
		)
		for _, fn := range actions {
			if fn != nil {
				fn()
			}
		}
	})
	return e
}

// Action renders a compact ghost button for checkpoint actions such as Restore.
func Action(label string, onClick func()) ui.Element {
	b := btn.Button(label, btn.ButtonProps{Variant: btn.Ghost, Size: btn.SizeXS})
	if onClick != nil {
		b.OnClick(onClick)
	}
	return b
}
