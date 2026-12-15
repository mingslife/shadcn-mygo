// Package trace is the shadcn/ui Trace for MyGo: the steps of a run as
// muted lines — an icon, a title and a duration — with collapsible groups
// indented behind a guide line.
package trace

import (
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
func Trace(c *ui.Context, content func()) ui.Element {
	e := ui.Column(c).Gap(6).FillWidth()
	e.Children(content)
	return e
}

// Line draws one step: the icon, its title and a trailing description, as
// a duration.
func Line(c *ui.Context, icon *ui.SVG, title, desc string, s Status) ui.Element {
	e := ui.Row(c).AlignItems(ui.Center).Gap(6).Shrink(0)
	if s == Pending {
		e.Opacity(0.6)
	}
	e.Children(func() { line(c, icon, title, desc, s) })
	return e
}

func line(c *ui.Context, icon *ui.SVG, title, desc string, s Status) {
	tk := theme.TokensOf(c)
	fg := tk.MutedForeground
	if s == Error {
		fg = tk.Destructive
	}
	if s == Running {
		sp := spinner.Spinner(c)
		sp.TextColor(fg)
	} else if icon != nil {
		ui.Icon(c, icon).FontSize(14).TextColor(fg).Shrink(0)
	}
	ui.Text(c, title).SingleLine().FontSize(13).TextColor(fg)
	if desc != "" {
		ui.Text(c, desc).SingleLine().FontSize(12).
			TextColor(tk.MutedForeground.Alpha(0.7)).MarginStart(2)
	}
}

// Collapsible draws a step folding its children behind a guide line; the
// trigger toggles *open.
func Collapsible(c *ui.Context, open *bool, icon *ui.SVG, title, desc string, s Status, content func()) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.Column(c).Gap(6).FillWidth()
	e.Children(func() {
		trigger := ui.Row(c).AlignItems(ui.Center).Gap(6).Shrink(0).
			Cursor(ui.CursorPointer).FocusRing(false)
		fg := tk.MutedForeground
		if s == Error {
			fg = tk.Destructive
		}
		if trigger.Hovered() && s != Error {
			fg = tk.Foreground
		}
		trigger.Children(func() {
			if icon != nil {
				ui.Icon(c, icon).FontSize(14).TextColor(fg).Shrink(0)
			}
			ui.Text(c, title).SingleLine().FontSize(13).TextColor(fg)
			if desc != "" {
				ui.Text(c, desc).SingleLine().FontSize(12).
					TextColor(tk.MutedForeground.Alpha(0.7)).MarginStart(2)
			}
			ui.Icon(c, chevron).FontSize(14).TextColor(fg).
				Rotate(90 * b2f(*open))
		})
		if trigger.Clicked() {
			*open = !*open
			// The chevron drew with the old flag; ask for the turn.
			c.Invalidate()
		}
		if *open {
			inner := ui.Column(c).Gap(6).MarginStart(7).PaddingStart(13).
				FillWidth().BorderWidth(0, 0, 0, 1).BorderColor(tk.Border)
			inner.Children(content)
		}
	})
	return e
}

func b2f(b bool) float32 {
	if b {
		return 1
	}
	return 0
}

var chevron = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m9 18 6-6-6-6"/></svg>`))
