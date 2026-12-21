// Package dialog is the shadcn/ui Dialog for MyGo: a modal panel over a
// frosted backdrop, bound to the caller's open flag. Clicking the backdrop or
// pressing Escape sets *open to false.
package dialog

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/button"
	"github.com/mingslife/shadcn-mygo/components/internal/modal"
	"github.com/mingslife/shadcn-mygo/theme"
)

type Props struct {
	// Width caps the panel; 0 uses 384 (sm:max-w-sm).
	Width float32
	// Title names the dialog for assistive technology.
	Title string
	// HideClose omits the corner button. Escape and backdrop dismissal still work.
	HideClose bool
}

var closeIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M18 6 6 18M6 6l12 12"/></svg>`))

const padding = 16

// Dialog shows the modal while *open, building content inside the panel. The
// panel and its frosted dim fade in over 100 ms, and fade out again when the
// flag clears, before the dialog goes.
func Dialog(c *ui.Context, open *bool, p Props, content func()) ui.Element {
	tk := theme.TokensOf(c)
	w := p.Width
	if w == 0 {
		w = 384
	}
	ww, _ := c.Size()
	return modal.Show(c, open, 0, func(panel ui.Element, away float32) {
		panel.Width(w).MaxWidth(max(0, ww-2*padding)).Padding(padding).Gap(16).
			Radius(tk.Radius+4).Clip().Background(tk.Popover).
			Border(1, tk.Foreground.Alpha(0.1)).TextColor(tk.Foreground).FontSize(14)
		modal.SetOpacity(panel, away)
		modal.SetZoom(panel, away)
		if p.Title != "" {
			panel.Label(p.Title)
		}
		panel.Children(func() {
			content()
			if p.HideClose {
				return
			}
			close := button.Button(c, "", button.ButtonProps{
				Variant: button.Ghost, Size: button.SizeIconSM, Icon: closeIcon, Title: "Close",
			}).Absolute().Top(8).End(8)
			if close.Clicked() {
				*open = false
				c.Invalidate()
			}
		})
	})
}

// Header draws the title and description block.
func Header(c *ui.Context, title, description string) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.Column(c).Gap(8)
	e.Children(func() {
		if title != "" {
			ui.Text(c, title).FontSize(16).FontWeight(500).FixedLineHeight(16).TextColor(tk.Foreground)
		}
		if description != "" {
			ui.Text(c, description).FontSize(14).FixedLineHeight(20).TextColor(tk.MutedForeground)
		}
	})
	return e
}

// Footer spans the panel's padding and aligns actions to the logical end.
func Footer(c *ui.Context, content func()) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.Row(c).Gap(8).Justify(ui.End).Wrap().Shrink(0).
		Margin(0, -padding, -padding, -padding).Padding(padding).
		BorderWidth(1, 0, 0, 0).BorderColor(tk.Border).
		Background(theme.Over(tk.Popover, tk.Muted.Alpha(0.5)))
	e.Children(content)
	return e
}
