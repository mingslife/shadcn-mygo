// Package tool is the shadcn/ui AI Elements Tool component for MyGo:
// a collapsible card displaying a tool invocation, its state, parameters, and output.
package tool

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/badge"
	"github.com/mingslife/shadcn-mygo/components/spinner"
	"github.com/mingslife/shadcn-mygo/theme"
)

type State int

const (
	Pending State = iota
	Running
	Completed
	Error
)

type Props struct {
	Name       string
	State      State
	Parameters string
	Output     string
	ErrorText  string
}

var (
	wrenchIcon  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.77-3.77a6 6 0 0 1-7.94 7.94l-6.91 6.91a2.12 2.12 0 0 1-3-3l6.91-6.91a6 6 0 0 1 7.94-7.94l-3.76 3.76z"/></svg>`))
	chevronIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m9 18 6-6-6-6"/></svg>`))
)

func stateLabel(st State) (string, badge.Variant) {
	switch st {
	case Running:
		return "Running", badge.Secondary
	case Completed:
		return "Completed", badge.Outline
	case Error:
		return "Error", badge.Destructive
	default:
		return "Pending", badge.Secondary
	}
}

// Tool renders a collapsible tool invocation card.
func Tool(open *ui.Signal[bool], p Props) ui.Element {
	if open == nil {
		open = ui.NewSignal(false)
	}
	tk := theme.TokensOf()
	e := ui.Column().Style(
		s.Width(s.Fill), s.Radius(tk.Radius), s.BorderWidth(1),
		s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })),
		s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Card })),
	)
	e.Children(func() {
		hdr := ui.Row().Style(
			s.Align(s.Center), s.Gap(8), s.Padding(10, 12), s.Width(s.Fill),
			s.Cursor(s.CursorPointer),
		).FocusRing(false)
		hdr.Children(func() {
			if p.State == Running {
				spinner.Spinner().Style(s.FontSize(14))
			} else {
				ui.Icon(wrenchIcon).Style(s.FontSize(14), s.NoShrink(true), s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })))
			}
			ui.Text(p.Name).Style(
				s.FontSize(13), s.FontWeight(500), s.SingleLine(true),
				s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
			)
			lbl, variant := stateLabel(p.State)
			badge.Badge(lbl, badge.Props{Variant: variant})
			ui.Box().Style(s.Grow(1))
			ui.Icon(chevronIcon).Style(
				s.FontSize(14),
				s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
				ui.LivePose(func() s.Transform {
					if open.Get() {
						return s.Transform{Rotate: 90}
					}
					return s.Transform{}
				}),
			)
		})
		hdr.OnClick(func() { open.Set(!open.Peek()) })

		ui.Show(open, func() {
			body := ui.Column().Style(
				s.Gap(10), s.Padding(12), s.Width(s.Fill),
				s.BorderWidth(1, 0, 0, 0),
				s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })),
			)
			body.Children(func() {
				if p.Parameters != "" {
					section("PARAMETERS", p.Parameters, false)
				}
				if p.ErrorText != "" {
					section("ERROR", p.ErrorText, true)
				} else if p.Output != "" {
					section("RESULT", p.Output, false)
				}
			})
		})
	})
	return e
}

func section(title, body string, isErr bool) {
	ui.Column().Style(s.Gap(4), s.Width(s.Fill)).Children(func() {
		ui.Text(title).Style(
			s.FontSize(11), s.FontWeight(600),
			s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
		)
		bg := theme.Adaptive(func(t *theme.Tokens) s.Color {
			if isErr {
				return t.Destructive.Alpha(0.1)
			}
			return t.Muted.Alpha(0.5)
		})
		fg := theme.Adaptive(func(t *theme.Tokens) s.Color {
			if isErr {
				return t.Destructive
			}
			return t.Foreground
		})
		ui.Box().Style(s.Padding(8, 10), s.Radius(6), s.Width(s.Fill), s.Background(bg)).Children(func() {
			ui.Text(body).Style(s.FontSize(12), s.Font("monospace"), s.TextColor(fg))
		})
	})
}
