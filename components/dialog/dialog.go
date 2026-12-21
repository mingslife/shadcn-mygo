// Package dialog is the shadcn/ui Dialog for MyGo: a modal panel over a
// frosted backdrop, bound to the caller's open signal. Clicking the backdrop or
// pressing Escape sets open to false.
package dialog

import (
	s "github.com/egoist/mygo/style"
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

// Dialog shows the modal while open is true, building content inside the panel.
// The panel and its frosted dim fade in over 100 ms, and fade out again when
// the signal clears, before the dialog goes.
func Dialog(open *ui.Signal[bool], p Props, content func()) {
	tk := theme.TokensOf()
	w := p.Width
	if w == 0 {
		w = 448
	}
	modal.Show(open, 0, func(panel ui.Element, away func() float32) {
		panel.Style(
			s.Width(w),
			s.MaxWidth(s.Percent(90)),
			s.Padding(24),
			s.Gap(16),
			s.Radius(tk.Radius),
			s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Background })),
			s.BorderWidth(1),
			s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })),
			s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
			s.FontSize(14),
			s.Shadow(
				s.BoxShadow{Y: 10, Blur: 15, Spread: -3, Color: s.RGBA(0, 0, 0, 0.1)},
				s.BoxShadow{Y: 4, Blur: 6, Spread: -4, Color: s.RGBA(0, 0, 0, 0.1)},
			),
		)
		modal.SetOpacity(panel, away)
		modal.SetZoom(panel, away)
		if p.Title != "" {
			panel.Label(p.Title)
		}
		panel.Children(content)
	})
}

// Header draws the title and description block.
func Header(title, description string) ui.Element {
	e := ui.Column().Style(s.Gap(6))
	e.Children(func() {
		if title != "" {
			ui.Text(title).Style(s.FontSize(18), s.FontWeight(600), s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })))
		}
		if description != "" {
			ui.Text(description).Style(s.FontSize(14), s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })))
		}
	})
	return e
}

// Footer opens the trailing action row, right-aligned with gap 8.
func Footer(content func()) ui.Element {
	e := ui.Row().Style(s.Gap(8), s.Justify(s.End))
	e.Children(content)
	return e
}
