// Package chainofthought is the shadcn/ui AI Elements Chain of Thought
// component for MyGo: a collapsible sequence of reasoning steps and search results.
package chainofthought

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/badge"
	"github.com/mingslife/shadcn-mygo/components/spinner"
	"github.com/mingslife/shadcn-mygo/theme"
)

type StepStatus int

const (
	Complete StepStatus = iota
	Active
	Pending
)

var (
	dotIcon     = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="4"/></svg>`))
	checkIcon   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20 6 9 17l-5-5"/></svg>`))
	chevronIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m9 18 6-6-6-6"/></svg>`))
)

// ChainOfThought draws a collapsible container of reasoning steps.
func ChainOfThought(open *ui.Signal[bool], title string, content func()) ui.Element {
	if open == nil {
		open = ui.NewSignal(true)
	}
	if title == "" {
		title = "Chain of Thought"
	}
	e := ui.Column().Style(s.Gap(8), s.Width(s.Fill))
	e.Children(func() {
		trigger := ui.Row().Style(
			s.Align(s.Center), s.Gap(6), s.Cursor(s.CursorPointer),
			s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
			s.Hover(s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground }))),
		).FocusRing(false)
		trigger.Children(func() {
			ui.Text(title).Style(s.FontSize(13), s.FontWeight(500), s.SingleLine(true))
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
			body := ui.Column().Style(s.Gap(8), s.Width(s.Fill), s.PaddingStart(4))
			body.Children(content)
		})
	})
	return e
}

// Step renders one step with status icon, label, optional description, and children.
func Step(label, description string, status StepStatus, icon *ui.SVG, extra ...func()) ui.Element {
	attrs := []s.Attr{s.Gap(8), s.Align(s.Start), s.Width(s.Fill)}
	if status == Pending {
		attrs = append(attrs, s.Opacity(0.55))
	}
	e := ui.Row().Style(attrs...)
	e.Children(func() {
		if status == Active {
			spinner.Spinner().Style(s.FontSize(14), s.MarginTop(2))
		} else {
			ic := icon
			if ic == nil {
				if status == Complete {
					ic = checkIcon
				} else {
					ic = dotIcon
				}
			}
			ui.Icon(ic).Style(
				s.FontSize(14), s.NoShrink(true), s.MarginTop(2),
				s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
			)
		}
		ui.Column().Style(s.Gap(4), s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Text(label).Style(
				s.FontSize(13), s.FontWeight(500),
				s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
			)
			if description != "" {
				ui.Text(description).Style(
					s.FontSize(12),
					s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
				)
			}
			for _, fn := range extra {
				if fn != nil {
					fn()
				}
			}
		})
	})
	return e
}

// SearchResults lays out compact badges for search hits inside a step.
func SearchResults(labels ...string) ui.Element {
	e := ui.Row().Style(s.Gap(6), s.Wrap(true))
	e.Children(func() {
		for _, lbl := range labels {
			badge.Badge(lbl, badge.Props{Variant: badge.Secondary})
		}
	})
	return e
}
