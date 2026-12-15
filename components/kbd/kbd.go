// Package kbd is the shadcn/ui Kbd for MyGo: a key cap in a muted box, and a
// group of them for a combination like ⌘K.
package kbd

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Kbd draws the key cap.
func Kbd(c *ui.Context, label string) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.Row(c).Center().Height(20).MinWidth(20).PaddingX(4).Radius(2).
		Background(tk.Muted).Shrink(0)
	e.Children(func() {
		ui.Text(c, label).SingleLine().FontSize(12).FontWeight(500).
			TextColor(tk.MutedForeground)
	})
	return e
}

// Group draws the caps of a combination side by side, gap 4.
func Group(c *ui.Context, keys ...string) ui.Element {
	e := ui.Row(c).Center().Gap(4)
	e.Children(func() {
		for _, k := range keys {
			Kbd(c, k)
		}
	})
	return e
}
