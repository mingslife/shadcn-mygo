// Package dialog is the shadcn/ui Dialog for MyGo: a modal panel over a
// frosted backdrop, bound to the caller's open signal. Clicking the backdrop or
// pressing Escape sets open to false.
package dialog

import (
	s "github.com/egoist/mygo/style"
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

// Dialog shows the modal while open is true, building content inside the panel.
// The panel and its frosted dim fade in over 100 ms, and fade out again when the
// flag clears, before the dialog goes.
func Dialog(open *ui.Signal[bool], p Props, content func()) {
	c := ui.Current()
	tk := theme.TokensOf()
	w := p.Width
	if w == 0 {
		w = 384
	}
	winSize := c.Size()
	modal.Show(open, 0, func(panel ui.Element, away func() float32) {
		panel.Style(
			s.Width(w),
			s.MaxWidth(func() s.Length { return s.Px(max(0, winSize.Get().Width-2*padding)) }),
			s.Padding(padding),
			s.Gap(16),
			s.Radius(tk.Radius+4),
			s.Overflow(s.Clip),
			s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Popover })),
			s.BorderWidth(1),
			s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground.Alpha(0.1) })),
			s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
			s.FontSize(14),
		)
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
			button.Button("", button.ButtonProps{
				Variant: button.Ghost, Size: button.SizeIconSM, Icon: closeIcon, Title: "Close",
			}).Style(s.Position(s.Absolute), s.Top(8), s.InsetEnd(8)).OnClick(func() {
				open.Set(false)
			})
		})
	})
}

// Header draws the title and description block.
func Header(title, description string) ui.Element {
	e := ui.Column().Style(s.Gap(8))
	e.Children(func() {
		if title != "" {
			ui.Text(title).Style(
				s.FontSize(16),
				s.FontWeight(500),
				s.FixedLineHeight(16),
				s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
			)
		}
		if description != "" {
			ui.Text(description).Style(
				s.FontSize(14),
				s.FixedLineHeight(20),
				s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
			)
		}
	})
	return e
}

// Footer spans the panel's padding and aligns actions to the logical end.
func Footer(content func()) ui.Element {
	e := ui.Row().Style(
		s.Gap(8),
		s.Justify(s.End),
		s.Wrap(true),
		s.NoShrink(true),
		s.Margin(0, -padding, -padding, -padding),
		s.Padding(padding),
		s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })),
		s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return theme.Over(t.Popover, t.Muted.Alpha(0.5)) })),
		s.BorderWidth(1, 0, 0, 0),
	)
	e.Children(content)
	return e
}
