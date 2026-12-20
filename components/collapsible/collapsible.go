// Package collapsible is the shadcn/ui Collapsible for MyGo: a trigger
// that shows or hides a panel, bound to the caller's open flag. New gives
// the parts to compose freely — style the Trigger as any button and place
// the Content wherever the panel belongs, as CollapsibleTrigger's render
// prop and CollapsibleContent do.
package collapsible

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

var chevron = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m6 9 6 6 6-6"/></svg>`))

// Parts are the pieces of one collapsible: the Trigger button, the
// Content panel and the Progress between closed and open.
type Parts struct{ p ui.CollapsibleParts }

// New creates a collapsible open while *open. The Trigger builds where
// New is called — style it with button.StyleButton, as the docs'
// CollapsibleTrigger render={<Button/>}; Content builds the panel
// wherever it is called, growing and clipping with the progress.
func New(c *ui.Context, open *bool) Parts {
	return Parts{p: ui.CollapsibleBase(c, open)}
}

// Trigger is the disclosure button: a click, Enter or Space toggles the
// open flag. Give it the look of a button and children.
func (p Parts) Trigger() ui.Element { return p.p.Trigger }

// Content builds fn in the panel while it is open or moving, clipping as
// it grows and shrinks; the returned column styles the panel. It is
// invalid while fully closed.
func (p Parts) Content(fn func()) ui.Element { return p.p.Panel(fn) }

// Progress is how far the panel is open, 0 closed to 1 open: turn a
// chevron from it.
func (p Parts) Progress() float32 { return p.p.Progress() }

// Collapsible draws the simple disclosure: a label row with a chevron
// that turns as the panel opens, and the content below while *open.
func Collapsible(c *ui.Context, open *bool, label string, content func()) ui.Element {
	tk := theme.TokensOf(c)
	p := New(c, open)
	p.Trigger().Cursor(ui.CursorPointer)
	p.Trigger().Children(func() {
		row := ui.Row(c).Center().Gap(8).FillWidth()
		row.Children(func() {
			ui.Text(c, label).SingleLine().Grow(1).FontSize(14).FontWeight(500).TextColor(tk.Foreground)
			ui.Icon(c, chevron).FontSize(16).TextColor(tk.MutedForeground).
				Rotate(180 * p.Progress())
		})
	})
	return p.Content(content)
}
