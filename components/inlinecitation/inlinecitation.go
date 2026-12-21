// Package inlinecitation is the shadcn/ui AI Elements Inline Citation component
// for MyGo: a compact source badge with a hover card showing citation details.
package inlinecitation

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/badge"
	"github.com/mingslife/shadcn-mygo/components/hovercard"
	"github.com/mingslife/shadcn-mygo/theme"
)

type Source struct {
	Title       string
	URL         string
	Description string
	Quote       string
}

// InlineCitation draws a compact source pill that opens a HoverCard on hover.
func InlineCitation(open *ui.Signal[bool], label string, sources []Source) ui.Element {
	if open == nil {
		open = ui.NewSignal(false)
	}
	pill := label
	if pill == "" {
		if len(sources) > 0 && sources[0].Title != "" {
			pill = sources[0].Title
		} else {
			pill = "Source"
		}
		if len(sources) > 1 {
			pill += " +" + strconv.Itoa(len(sources)-1)
		}
	}
	trigger := badge.Badge(pill, badge.Props{Variant: badge.Secondary})
	hovercard.Card(trigger, open, hovercard.Props{Width: 280}, func() {
		ui.Column().Style(s.Gap(8), s.Width(s.Fill)).Children(func() {
			for _, src := range sources {
				ui.Column().Style(s.Gap(2), s.Width(s.Fill)).Children(func() {
					if src.Title != "" {
						ui.Text(src.Title).Style(s.FontSize(13), s.FontWeight(600), s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })))
					}
					if src.URL != "" {
						ui.Text(src.URL).Style(s.FontSize(11), s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })))
					}
					if src.Description != "" {
						ui.Text(src.Description).Style(s.FontSize(12), s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })))
					}
					if src.Quote != "" {
						ui.Box().Style(
							s.PaddingStart(8), s.BorderWidth(0, 0, 0, 2),
							s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })),
						).Children(func() {
							ui.Text(src.Quote).Style(s.FontSize(12), s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })))
						})
					}
				})
			}
		})
	})
	return trigger
}
