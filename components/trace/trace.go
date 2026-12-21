// Package trace is the shadcn/ui Trace for MyGo: the steps of a run as
// muted lines — an icon, a title and a duration — with collapsible groups
// indented behind a guide line.
package trace

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/spinner"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Status colors a step.
type Status int

const (
	// Done is a settled step, in the muted color.
	Done Status = iota
	// Running spins the step's icon.
	Running
	// Error colors the step with the destructive color.
	Error
	// Pending fades the step to 60%.
	Pending
)

// Trace stacks the steps, gap 6.
func Trace(content func()) ui.Element {
	e := ui.Column().Style(style.Gap(6), style.Width(style.Fill))
	e.Children(content)
	return e
}

// Line draws one step: the icon, its title and a trailing description, as
// a duration.
func Line(icon *ui.SVG, title, desc string, s Status) ui.Element {
	attrs := []style.Attr{style.Align(style.Center), style.Gap(6), style.NoShrink(true)}
	if s == Pending {
		attrs = append(attrs, style.Opacity(0.6))
	}
	e := ui.Row().Style(attrs...)
	e.Children(func() { line(icon, title, desc, s) })
	return e
}

func line(icon *ui.SVG, title, desc string, s Status) {
	fg := theme.Adaptive(func(t *theme.Tokens) style.Color {
		if s == Error {
			return t.Destructive
		}
		return t.MutedForeground
	})
	if s == Running {
		spinner.Spinner().Style(style.TextColor(fg))
	} else if icon != nil {
		ui.Icon(icon).Style(style.FontSize(14), style.TextColor(fg), style.NoShrink(true))
	}
	ui.Text(title).Style(style.SingleLine(true), style.FontSize(13), style.TextColor(fg))
	if desc != "" {
		ui.Text(desc).Style(
			style.SingleLine(true), style.FontSize(12),
			style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.MutedForeground.Alpha(0.7) })),
			style.MarginStart(2),
		)
	}
}

// Collapsible draws a step folding its children behind a guide line; the
// trigger toggles open.
func Collapsible(open *ui.Signal[bool], icon *ui.SVG, title, desc string, s Status, content func()) ui.Element {
	fg := theme.Adaptive(func(t *theme.Tokens) style.Color {
		if s == Error {
			return t.Destructive
		}
		return t.MutedForeground
	})
	e := ui.Column().Style(style.Gap(6), style.Width(style.Fill))
	e.Children(func() {
		triggerAttrs := []style.Attr{
			style.Align(style.Center), style.Gap(6), style.NoShrink(true),
			style.Cursor(style.CursorPointer), style.TextColor(fg),
		}
		if s != Error {
			triggerAttrs = append(triggerAttrs, style.Hover(style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground }))))
		}
		trigger := ui.Row().Style(triggerAttrs...).FocusRing(false)
		trigger.Children(func() {
			if icon != nil {
				ui.Icon(icon).Style(style.FontSize(14), style.NoShrink(true))
			}
			ui.Text(title).Style(style.SingleLine(true), style.FontSize(13))
			if desc != "" {
				ui.Text(desc).Style(
					style.SingleLine(true), style.FontSize(12),
					style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.MutedForeground.Alpha(0.7) })),
					style.MarginStart(2),
				)
			}
			ui.Icon(chevron).Style(
				style.FontSize(14),
				ui.LivePose(func() style.Transform {
					if open.Get() {
						return style.Transform{Rotate: 90}
					}
					return style.Transform{}
				}),
			)
		})
		trigger.OnClick(func() {
			open.Set(!open.Peek())
		})
		ui.Show(open, func() {
			inner := ui.Column().Style(
				style.Gap(6), style.MarginStart(7), style.PaddingStart(13), style.Width(style.Fill),
				style.BorderColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Border })),
				style.BorderWidth(0, 0, 0, 1),
			)
			inner.Children(content)
		})
	})
	return e
}

var chevron = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m9 18 6-6-6-6"/></svg>`))
