// Package trace is the shadcn/ui Trace for MyGo: the steps of a run as
// muted lines — an icon, a title and a duration — with collapsible groups
// indented behind a guide line.
package trace

import (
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
func Trace(c *ui.Context, content func()) ui.Element {
	e := ui.Column(c).Gap(8).FillWidth().MinWidth(0)
	e.Children(content)
	return e
}

// Line draws one step: the icon, its title and a trailing description, as
// a duration.
func Line(c *ui.Context, icon *ui.SVG, title, desc string, s Status) ui.Element {
	e := ui.Row(c).AlignItems(ui.Center).AlignSelf(ui.Start).
		MaxWidthPercent(100).MinWidth(0).Gap(8).Shrink(1)
	if s == Pending {
		e.Opacity(0.6)
	}
	e.Children(func() { line(c, icon, title, desc, s, false) })
	return e
}

func line(c *ui.Context, icon *ui.SVG, title, desc string, s Status, hovered bool) {
	tk := theme.TokensOf(c)
	fg := tk.MutedForeground
	if s == Error {
		fg = tk.Destructive
	} else if hovered {
		fg = tk.Foreground
	}
	if icon != nil {
		ui.Icon(c, icon).FontSize(16).TextColor(fg).Shrink(0)
	} else if s == Running {
		spinner.Spinner(c).FontSize(16).TextColor(fg).Shrink(0)
	}
	drawTitle := func() ui.Element {
		return ui.Text(c, title).SingleLine().MinWidth(0).Shrink(1).FontSize(14).TextColor(fg)
	}
	if s == Running && !c.Preferences().ReduceMotion {
		ui.Box(c).MinWidth(0).Shrink(1).Clip().Children(func() {
			shimmer.Text(c, tk, drawTitle)
		})
	} else {
		drawTitle()
	}
	if desc != "" {
		ui.Text(c, desc).SingleLine().Shrink(0).FontSize(14).
			TextColor(tk.MutedForeground.Alpha(0.7))
	}
}

// Collapsible draws a step folding its children behind a guide line; the
// trigger toggles *open.
func Collapsible(c *ui.Context, open *bool, icon *ui.SVG, title, desc string, s Status, content func()) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.Column(c).FillWidth().MinWidth(0)
	e.Children(func() {
		parts := ui.CollapsibleBase(c, open)
		trigger := parts.Trigger.AlignItems(ui.Center).AlignSelf(ui.Start).
			Justify(ui.Start).Gap(4).MinWidth(0).MaxWidthPercent(100).Shrink(1).
			Cursor(ui.CursorPointer).Role(ui.RoleButton).Label(title).
			Radius(tk.Radius).FocusRing(false)
		if desc != "" {
			trigger.Description(desc)
		}
		if trigger.FocusVisible() {
			trigger.Shadow(0, 0, 0, 3, tk.Ring.Alpha(0.5))
		}
		hovered := trigger.Hovered()
		trigger.Children(func() {
			row := ui.Row(c).AlignItems(ui.Center).Gap(8).MinWidth(0).Shrink(1)
			if s == Pending {
				row.Opacity(0.6)
			}
			row.Children(func() { line(c, icon, title, desc, s, hovered) })
			fg := tk.MutedForeground
			if s == Error {
				fg = tk.Destructive
			} else if hovered {
				fg = tk.Foreground
			}
			ui.Icon(c, chevron).FontSize(16).TextColor(fg).Shrink(0).
				Rotate(90 * parts.Progress())
		})
		panel := parts.Panel(func() {
			inner := ui.Column(c).Gap(8).MarginStart(7).MarginBottom(4).
				PaddingStart(16).PaddingEnd(4).MinWidth(0).
				FillWidth().BorderWidth(0, 0, 0, 1).BorderColor(tk.Border)
			inner.Children(content)
		})
		if panel.Valid() {
			// Include the gap in the animated height so closing reaches zero
			// without a final jump when the panel is removed.
			panel.FillWidth().MinWidth(0).PaddingTop(8)
		}
	})
	return e
}

var chevron = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m9 18 6-6-6-6"/></svg>`))
