// Package toast is the shadcn/ui Toast (Sonner-style) for MyGo: a Host in
// the view renders the window's toasts at the bottom right; send them with
// Show from anywhere in the view.
package toast

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Show queues a toast with title and description.
func Show(title, description string) {
	ui.Current().AddToast(ui.Toast{Title: title, Description: description})
}

// Host renders the toast viewport; call it once in the view.
func Host() {
	tk := theme.TokensOf()
	ui.ToastViewportBase(func(viewport ui.Element) {
		viewport.Style(s.Padding(16), s.Align(s.End), s.Gap(8))
	}, func(t ui.ToastParts) {
		t.Root.Style(
			s.Direction(s.Vertical),
			s.Gap(2),
			s.Padding(12, 16),
			s.Width(320),
			s.Radius(tk.Radius),
			s.Background(theme.Adaptive(func(tk *theme.Tokens) s.Color { return tk.Background })),
			s.BorderWidth(1),
			s.BorderColor(theme.Adaptive(func(tk *theme.Tokens) s.Color { return tk.Border })),
			s.Shadow(
				s.BoxShadow{Y: 10, Blur: 15, Spread: -3, Color: s.RGBA(0, 0, 0, 0.1)},
				s.BoxShadow{Y: 4, Blur: 6, Spread: -4, Color: s.RGBA(0, 0, 0, 0.1)},
			),
		)
		t.Root.Children(func() {
			if t.Title != "" {
				ui.Text(t.Title).Style(s.FontSize(14), s.FontWeight(500), s.TextColor(theme.Adaptive(func(tk *theme.Tokens) s.Color { return tk.Foreground })))
			}
			if t.Description != "" {
				ui.Text(t.Description).Style(s.FontSize(13), s.TextColor(theme.Adaptive(func(tk *theme.Tokens) s.Color { return tk.MutedForeground })))
			}
		})
	})
}
