// Package stacktrace is the shadcn/ui AI Elements Stack Trace component for
// MyGo: an error header with collapsible stack frames distinguishing user vs internal frames.
package stacktrace

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	btn "github.com/mingslife/shadcn-mygo/components/button"
	"github.com/mingslife/shadcn-mygo/theme"
)

type Frame struct {
	Function string
	File     string
	Line     int
	Internal bool
}

type Props struct {
	ErrorType string
	Message   string
	Frames    []Frame
}

var alertIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><line x1="12" x2="12" y1="8" y2="12"/><line x1="12" x2="12.01" y1="16" y2="16"/></svg>`))

// StackTrace renders an error summary and collapsible stack frames.
func StackTrace(open *ui.Signal[bool], p Props) ui.Element {
	if open == nil {
		open = ui.NewSignal(true)
	}
	tk := theme.TokensOf()
	c := ui.Current()
	e := ui.Column().Style(
		s.Width(s.Fill), s.Radius(tk.Radius), s.BorderWidth(1), s.Overflow(s.Clip),
		s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })),
		s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Background })),
	)
	e.Children(func() {
		hdr := ui.Row().Style(
			s.Align(s.Center), s.Gap(8), s.Padding(10, 12), s.Width(s.Fill), s.Cursor(s.CursorPointer),
			s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Destructive.Alpha(0.08) })),
		).FocusRing(false)
		hdr.Children(func() {
			ui.Icon(alertIcon).Style(s.FontSize(15), s.NoShrink(true), s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Destructive })))
			if p.ErrorType != "" {
				ui.Text(p.ErrorType+":").Style(s.FontSize(13), s.FontWeight(600), s.Font("monospace"), s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Destructive })))
			}
			ui.Text(p.Message).Style(s.FontSize(13), s.Grow(1), s.MinWidth(0), s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })))
			btn.Button("Copy", btn.ButtonProps{Variant: btn.Ghost, Size: btn.SizeXS}).OnClick(func() {
				c.WriteClipboard(p.ErrorType + ": " + p.Message)
			})
		})
		hdr.OnClick(func() { open.Set(!open.Peek()) })

		ui.Show(open, func() {
			ui.Column().Style(
				s.Gap(4), s.Padding(10, 12), s.Width(s.Fill),
				s.BorderWidth(1, 0, 0, 0),
				s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })),
			).Children(func() {
				for _, f := range p.Frames {
					rowAttrs := []s.Attr{s.Gap(6), s.Align(s.Center), s.Width(s.Fill)}
					if f.Internal {
						rowAttrs = append(rowAttrs, s.Opacity(0.55))
					}
					ui.Row().Style(rowAttrs...).Children(func() {
						ui.Text("at "+f.Function).Style(s.FontSize(12), s.Font("monospace"), s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })))
						loc := f.File
						if f.Line > 0 {
							loc += ":" + strconv.Itoa(f.Line)
						}
						ui.Text("("+loc+")").Style(s.FontSize(12), s.Font("monospace"), s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })))
					})
				}
			})
		})
	})
	return e
}
