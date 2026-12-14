// Package toast is the shadcn/ui Toast (Sonner-style) for MyGo: a Host in
// the view renders the window's toasts at the bottom right; send them with
// Show from anywhere in the view.
package toast

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Show queues a toast with title and description.
func Show(c *ui.Context, title, description string) {
	c.AddToast(ui.Toast{Title: title, Description: description})
}

// Host renders the toast viewport; call it once in the view.
func Host(c *ui.Context) ui.Element {
	tk := theme.TokensOf(c)
	return ui.ToastViewportBase(c, func(viewport ui.Element, toasts []ui.Toast) {
		viewport.Padding(16).AlignItems(ui.End).Gap(8)
		for _, t := range toasts {
			toast := ui.ToastBase(c, t)
			toast.Root.Column().Gap(2).Padding(12, 16).Width(320).
				Radius(tk.Radius).Background(tk.Background).
				Border(1, tk.Border).
				Shadow(0, 10, 15, -3, ui.RGBA(0, 0, 0, 0.1)).
				Shadow(0, 4, 6, -4, ui.RGBA(0, 0, 0, 0.1))
			toast.Root.Children(func() {
				if t.Title != "" {
					ui.Text(c, t.Title).FontSize(14).FontWeight(500).TextColor(tk.Foreground)
				}
				if t.Description != "" {
					ui.Text(c, t.Description).FontSize(13).TextColor(tk.MutedForeground)
				}
			})
		}
	})
}
