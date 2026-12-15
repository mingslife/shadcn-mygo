// Package alertdialog is the shadcn/ui Alert Dialog for MyGo: a small modal
// asking to confirm an action, on the Dialog's frosted backdrop.
package alertdialog

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/internal/modal"
	"github.com/mingslife/shadcn-mygo/theme"
)

// AlertDialog shows the confirmation while *open; content builds the body
// between the header (title, description) and the action row. It fades in and
// out with its backdrop, as the Dialog does.
func AlertDialog(c *ui.Context, open *bool, title, description string, actions func()) ui.Element {
	tk := theme.TokensOf(c)
	return modal.Show(c, open, 0, func(panel ui.Element, away float32) {
		panel.Width(384).MaxWidthPercent(90).Gap(16).Padding(24).
			Radius(tk.Radius).Background(tk.Background).
			Border(1, tk.Border).TextColor(tk.Foreground).FontSize(14).
			Shadow(0, 10, 15, -3, ui.RGBA(0, 0, 0, 0.1)).
			Shadow(0, 4, 6, -4, ui.RGBA(0, 0, 0, 0.1))
		modal.SetOpacity(panel, away)
		modal.SetZoom(panel, away)
		panel.Label(title)
		panel.Children(func() {
			ui.Column(c).Gap(6).Children(func() {
				if title != "" {
					ui.Text(c, title).FontSize(18).FontWeight(600).TextColor(tk.Foreground)
				}
				if description != "" {
					ui.Text(c, description).FontSize(14).TextColor(tk.MutedForeground)
				}
			})
			if actions != nil {
				ui.Row(c).Gap(8).Justify(ui.End).Children(actions)
			}
		})
	})
}
