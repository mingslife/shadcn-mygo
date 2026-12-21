// Package reasoning is the shadcn/ui AI Elements Reasoning component for MyGo:
// a collapsible block displaying model thought duration and reasoning text.
package reasoning

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/spinner"
	"github.com/mingslife/shadcn-mygo/theme"
)

type Props struct {
	Streaming bool
	Duration  int // seconds; 0 shows "Thought for a few seconds"
	Title     string
}

var (
	brainIcon   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 5a3 3 0 1 0-5.997.125 4 4 0 0 0-2.526 5.77 4 4 0 0 0 .556 6.588A4 4 0 1 0 12 18Z"/><path d="M12 5a3 3 0 1 1 5.997.125 4 4 0 0 1 2.526 5.77 4 4 0 0 1-.556 6.588A4 4 0 1 1 12 18Z"/></svg>`))
	chevronIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m9 18 6-6-6-6"/></svg>`))
)

// Reasoning renders a collapsible reasoning panel controlled by open.
func Reasoning(open *ui.Signal[bool], p Props, content func()) ui.Element {
	if open == nil {
		open = ui.NewSignal(p.Streaming)
	}
	label := p.Title
	if label == "" {
		if p.Streaming {
			label = "Thinking..."
		} else if p.Duration > 0 {
			label = "Thought for " + strconv.Itoa(p.Duration) + "s"
		} else {
			label = "Thought for a few seconds"
		}
	}
	e := ui.Column().Style(s.Gap(6), s.Width(s.Fill))
	e.Children(func() {
		trigger := ui.Row().Style(
			s.Align(s.Center), s.Gap(6), s.Cursor(s.CursorPointer),
			s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
			s.Hover(s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground }))),
		).FocusRing(false)
		trigger.Children(func() {
			if p.Streaming {
				spinner.Spinner().Style(s.FontSize(14))
			} else {
				ui.Icon(brainIcon).Style(s.FontSize(14), s.NoShrink(true))
			}
			ui.Text(label).Style(s.FontSize(13), s.FontWeight(500), s.SingleLine(true))
			ui.Icon(chevronIcon).Style(
				s.FontSize(13),
				ui.LivePose(func() s.Transform {
					if open.Get() {
						return s.Transform{Rotate: 90}
					}
					return s.Transform{}
				}),
			)
		})
		trigger.OnClick(func() { open.Set(!open.Peek()) })

		ui.Show(open, func() {
			body := ui.Column().Style(
				s.Gap(6), s.Padding(8, 12), s.Width(s.Fill),
				s.BorderWidth(0, 0, 0, 2),
				s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })),
				s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
				s.FontSize(13),
			)
			body.Children(content)
		})
	})
	return e
}
