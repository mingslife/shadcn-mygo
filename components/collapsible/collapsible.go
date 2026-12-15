// Package collapsible is the shadcn/ui Collapsible for MyGo: a trigger row
// that shows or hides a panel below it, bound to the caller's open flag.
package collapsible

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

var chevron = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m6 9 6 6 6-6"/></svg>`))

// Collapsible draws the trigger with label and a chevron that turns as the
// panel opens, and the panel content below while *open.
func Collapsible(c *ui.Context, open *bool, label string, content func()) ui.Element {
	tk := theme.TokensOf(c)
	parts := ui.CollapsibleBase(c, open)
	parts.Trigger.Cursor(ui.CursorPointer)
	parts.Trigger.Children(func() {
		row := ui.Row(c).Center().Gap(8).FillWidth()
		row.Children(func() {
			ui.Text(c, label).SingleLine().Grow(1).FontSize(14).FontWeight(500).TextColor(tk.Foreground)
			ui.Icon(c, chevron).FontSize(16).TextColor(tk.MutedForeground).
				Rotate(180 * parts.Progress())
		})
	})
	return parts.Panel(content)
}
