// Package dialog is the shadcn/ui Dialog for MyGo: a modal panel over a
// frosted backdrop, bound to the caller's open flag. Clicking the backdrop or
// pressing Escape sets *open to false.
package dialog

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/internal/modal"
	"github.com/mingslife/shadcn-mygo/theme"
)

type Props struct {
	// Width caps the panel; 0 uses 448 (sm:max-w-lg).
	Width float32
	// Title names the dialog for assistive technology.
	Title string
}

// Dialog shows the modal while *open, building content inside the panel. The
// panel and its frosted dim fade in over 100 ms, and fade out again when the
// flag clears, before the dialog goes.
func Dialog(c *ui.Context, open *bool, p Props, content func()) ui.Element {
	tk := theme.TokensOf(c)
	w := p.Width
	if w == 0 {
		w = 448
	}
	return modal.Show(c, open, 0, func(panel ui.Element, away float32) {
		panel.Width(w).MaxWidthPercent(90).Padding(24).Gap(16).
			Radius(tk.Radius).Background(tk.Background).
			Border(1, tk.Border).TextColor(tk.Foreground).FontSize(14).
			Shadow(0, 10, 15, -3, ui.RGBA(0, 0, 0, 0.1)).
			Shadow(0, 4, 6, -4, ui.RGBA(0, 0, 0, 0.1))
		modal.SetOpacity(panel, away)
		modal.SetZoom(panel, away)
		if p.Title != "" {
			panel.Label(p.Title)
		}
		panel.Children(content)
	})
}

// Header draws the title and description block.
func Header(c *ui.Context, title, description string) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.Column(c).Gap(6)
	e.Children(func() {
		if title != "" {
			ui.Text(c, title).FontSize(18).FontWeight(600).TextColor(tk.Foreground)
		}
		if description != "" {
			ui.Text(c, description).FontSize(14).TextColor(tk.MutedForeground)
		}
	})
	return e
}

// Footer opens the trailing action row, right-aligned with gap 8.
func Footer(c *ui.Context, content func()) ui.Element {
	e := ui.Row(c).Gap(8).Justify(ui.End)
	e.Children(content)
	return e
}
