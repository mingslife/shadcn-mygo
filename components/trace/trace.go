// Package trace is the shadcn/ui Trace for MyGo: the steps of a run as
// muted lines — an icon, a title and a duration — with collapsible groups
// indented behind a guide line.
package trace

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/internal/shimmer"
	"github.com/mingslife/shadcn-mygo/components/spinner"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Status colors a step.
type Status int

const (
	// Done is a settled step, in the muted color.
	Done Status = iota
	// Running shimmers the title; a nil icon displays a spinner.
	Running
	// Error colors the step with the destructive color.
	Error
	// Pending fades the step to 60%.
	Pending
)

// Trace stacks the steps. A Line can also be placed inside a button or link
// element, leaving activation and accessibility to that enclosing element.
func Trace(content func()) ui.Element {
	e := ui.Column().Style(style.Gap(8), style.Width(style.Fill), style.MinWidth(0))
	e.Children(content)
	return e
}

// Line draws one step: the icon, its title and a trailing description, as
// a duration.
func Line(icon *ui.SVG, title, desc string, s Status) ui.Element {
	attrs := []style.Attr{style.Align(style.Center), style.AlignSelf(style.Start), style.MaxWidth(style.Percent(100)), style.MinWidth(0), style.Gap(8), style.Shrink(1)}
	if s == Pending {
		attrs = append(attrs, style.Opacity(0.6))
	}
	e := ui.Row().Style(attrs...)
	e.Children(func() { line(icon, title, desc, s, false) })
	return e
}

func line(icon *ui.SVG, title, desc string, s Status, hovered bool) {
	c := ui.Current()
	tk := theme.TokensOf()
	fg := tk.MutedForeground
	if s == Error {
		fg = tk.Destructive
	} else if hovered {
		fg = tk.Foreground
	}
	if icon != nil {
		ui.Icon(icon).Style(style.FontSize(16), style.TextColor(fg), style.NoShrink(true))
	} else if s == Running {
		spinner.Spinner().Style(style.FontSize(16), style.TextColor(fg), style.NoShrink(true))
	}
	drawTitle := func() ui.Element {
		return ui.Text(title).Style(style.SingleLine(true), style.MinWidth(0), style.Shrink(1), style.FontSize(14), style.LineHeight(20.0/14), style.TextColor(fg))
	}
	if s == Running && !c.Preferences().ReduceMotion {
		ui.Box().Style(style.MinWidth(0), style.Shrink(1), style.Overflow(style.Clip)).Children(func() {
			shimmer.Text(tk, drawTitle)
		})
	} else {
		drawTitle()
	}
	if desc != "" {
		ui.Text(desc).Style(style.SingleLine(true), style.NoShrink(true), style.FontSize(14), style.LineHeight(20.0/14), style.TextColor(tk.MutedForeground.Alpha(0.7)))
	}
}

var chevronMotion = ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.CubicBezier(0.4, 0, 0.2, 1)}

// Collapsible draws a step folding its children behind a guide line; the
// trigger toggles open.
func Collapsible(open *ui.Signal[bool], icon *ui.SVG, title, desc string, s Status, content func()) ui.Element {
	tk := theme.TokensOf()
	e := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0))
	e.Children(func() {
		parts := ui.CollapsibleBase(open)
		trigger := parts.Trigger.Style(
			style.Align(style.Center), style.AlignSelf(style.Start), style.Justify(style.Start),
			style.Gap(4), style.MinWidth(0), style.MaxWidth(style.Percent(100)), style.Shrink(1),
			style.Cursor(style.CursorPointer), style.Radius(tk.Radius),
			style.FocusVisible(style.BorderWidth(1), style.BorderColor(tk.Ring), style.Shadow(style.BoxShadow{Spread: 3, Color: tk.Ring.Alpha(0.5)})),
		).Role(ui.RoleButton).Label(title).FocusRing(false).Group()
		if desc != "" {
			trigger.Description(desc)
		}
		trigger.Children(func() {
			rowAttrs := []style.Attr{style.Align(style.Center), style.Gap(8), style.MinWidth(0), style.Shrink(1)}
			if s == Pending {
				rowAttrs = append(rowAttrs, style.Opacity(0.6))
			}
			row := ui.Row().Style(rowAttrs...)
			row.Children(func() { line(icon, title, desc, s, false) })
			fg := tk.MutedForeground
			if s == Error {
				fg = tk.Destructive
			} else {
				// The chevron brightens with the row while the trigger is
				// hovered, as group-hover:text-foreground.
				fg = theme.Adaptive(func(t *theme.Tokens) style.Color { return t.MutedForeground })
			}
			prog := ui.AnimateTo(func() float32 {
				if open.Get() {
					return 1
				}
				return 0
			}, chevronMotion)
			iconAttrs := []style.Attr{style.FontSize(16), style.TextColor(fg), style.NoShrink(true), style.Rotate(func() float32 { return 90 * prog.Get() })}
			if s != Error {
				iconAttrs = append(iconAttrs, style.GroupHover(style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground }))))
			}
			ui.Icon(chevron).Style(iconAttrs...)
		})
		parts.Panel(func(panel ui.Element) {
			inner := ui.Column().Style(
				style.Gap(8), style.MarginStart(7), style.Margin(8, 0, 4, 0),
				style.PaddingStart(16), style.PaddingEnd(4), style.MinWidth(0), style.Width(style.Fill),
				style.BorderColor(tk.Border), style.BorderWidth(0, 0, 0, 1),
			)
			inner.Children(content)
		})
	})
	return e
}

var chevron = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m9 18 6-6-6-6"/></svg>`))
