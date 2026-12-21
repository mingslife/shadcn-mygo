// Package terminal is the shadcn/ui AI Elements Terminal component for MyGo:
// a monospace output panel with header, status indicator, copy, and clear actions.
package terminal

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	btn "github.com/mingslife/shadcn-mygo/components/button"
	"github.com/mingslife/shadcn-mygo/components/spinner"
	"github.com/mingslife/shadcn-mygo/theme"
)

type Props struct {
	Title     string
	Streaming bool
	Height    float32
	OnClear   func()
}

var termIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="4 17 10 11 4 5"/><line x1="12" x2="20" y1="19" y2="19"/></svg>`))

// Terminal renders a terminal output container.
func Terminal(output string, p Props) ui.Element {
	title := p.Title
	if title == "" {
		title = "Terminal"
	}
	h := p.Height
	if h <= 0 {
		h = 180
	}
	tk := theme.TokensOf()
	c := ui.Current()
	e := ui.Column().Style(
		s.Width(s.Fill), s.Radius(tk.Radius), s.BorderWidth(1), s.Overflow(s.Clip),
		s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })),
		s.Background(s.Hex("#09090b")),
	)
	e.Children(func() {
		ui.Row().Style(
			s.Align(s.Center), s.Gap(8), s.Padding(8, 12), s.Width(s.Fill),
			s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Hex("#27272a")),
		).Children(func() {
			ui.Icon(termIcon).Style(s.FontSize(14), s.TextColor(s.Hex("#a1a1aa")))
			ui.Text(title).Style(s.FontSize(12), s.FontWeight(500), s.TextColor(s.Hex("#e4e4e7")))
			if p.Streaming {
				spinner.Spinner().Style(s.FontSize(12), s.TextColor(s.Hex("#a1a1aa")))
			}
			ui.Box().Style(s.Grow(1))
			btn.Button("Copy", btn.ButtonProps{Variant: btn.Ghost, Size: btn.SizeXS}).Style(s.TextColor(s.Hex("#a1a1aa"))).OnClick(func() {
				c.WriteClipboard(output)
			})
			if p.OnClear != nil {
				btn.Button("Clear", btn.ButtonProps{Variant: btn.Ghost, Size: btn.SizeXS}).Style(s.TextColor(s.Hex("#a1a1aa"))).OnClick(p.OnClear)
			}
		})
		ui.ScrollView().Style(s.Height(h), s.Width(s.Fill)).Children(func() {
			ui.Box().Style(s.Padding(12), s.Width(s.Fill)).Children(func() {
				ui.Text(output).Style(s.FontSize(12), s.Font("monospace"), s.TextColor(s.Hex("#f4f4f5")))
			})
		})
	})
	return e
}
