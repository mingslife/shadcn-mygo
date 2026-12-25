// Package dialog is the shadcn/ui Dialog for MyGo: a modal panel over a
// frosted backdrop, bound to the caller's open signal. Clicking the backdrop
// or pressing Escape sets open to false.
package dialog

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/button"
	"github.com/mingslife/shadcn-mygo/components/direction"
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
	// Rhea styles the panel as the base-rhea dialog: p-6, gap-6, rounded-3xl
	// (24), shadow-xl, ring-foreground/5, header gap 6, and a secondary close
	// button at top-4/right-4 over the 30% blurred backdrop, as the Drawer
	// page's responsive example.
	Rhea bool
}

// dialogRhea tells Header which gap to use while Dialog builds its content.
var dialogRhea bool

var closeIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M18 6 6 18M6 6l12 12"/></svg>`))

const padding = 16

// Dialog shows the modal while open is true, building content inside the
// panel. The panel and its frosted dim fade in over 100 ms, and fade out
// again when the signal clears, before the dialog goes.
func Dialog(open *ui.Signal[bool], p Props, content func()) {
	tk := theme.TokensOf()
	w := p.Width
	if w == 0 {
		w = 384
	}
	ww := ui.Current().Size()
	rtl := direction.RTL()
	pad, gap, radius := float32(padding), float32(16), tk.Radius+4
	opts := modal.Options{}
	closeTop, closeInset := float32(8), float32(8)
	ringAlpha := float32(0.1)
	if p.Rhea {
		pad, gap, radius = 24, 24, min(24, tk.Radius+16)
		opts = modal.Options{BlurSigma: 8, DimAlpha: 0.3}
		closeTop, closeInset = 16, 16
		ringAlpha = 0.05
	}
	panelAttrs := []s.Attr{
		s.Width(w),
		s.MaxWidth(func() s.Length { return s.Px(max(0, ww.Get().Width-2*padding)) }),
		s.Padding(pad),
		s.Gap(gap),
		s.Radius(radius),
		s.Overflow(s.Clip),
		s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Popover })),
		s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
		s.FontSize(14),
	}
	if p.Rhea {
		// ring-foreground/5 (dark /10) and shadow-xl.
		panelAttrs = append(panelAttrs,
			s.Shadow(
				s.BoxShadow{Spread: 1, Color: theme.Adaptive(func(t *theme.Tokens) s.Color {
					if t.Dark {
						return t.Foreground.Alpha(0.1)
					}
					return t.Foreground.Alpha(ringAlpha)
				})},
				s.BoxShadow{Y: 20, Blur: 25, Spread: -5, Color: s.RGBA(0, 0, 0, .1)},
				s.BoxShadow{Y: 8, Blur: 10, Spread: -6, Color: s.RGBA(0, 0, 0, .1)},
			),
		)
	} else {
		// cn-dialog-content: ring-foreground/10 as a spread shadow, no border or
		// cast shadow.
		panelAttrs = append(panelAttrs, s.Shadow(s.BoxShadow{Spread: 1, Color: theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground.Alpha(ringAlpha) })}))
	}
	modal.ShowWith(open, 0, func(panel ui.Element, away func() float32) {
		panel.Style(panelAttrs...)
		modal.SetOpacity(panel, away)
		modal.SetZoom(panel, away)
		if p.Title != "" {
			panel.Label(p.Title)
		}
		panel.Children(func() {
			wasRhea := dialogRhea
			dialogRhea = p.Rhea
			content()
			dialogRhea = wasRhea
			if p.HideClose {
				return
			}
			close := button.Button("", button.ButtonProps{
				Variant: button.Ghost, Size: button.SizeIconSM, Icon: closeIcon, Title: "Close",
			})
			if p.Rhea {
				close.Style(s.Radius(tk.Radius+8), s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Secondary })))
			}
			if rtl {
				close.Style(s.Position(s.Absolute), s.Top(closeTop), s.Left(closeInset))
			} else {
				close.Style(s.Position(s.Absolute), s.Top(closeTop), s.Right(closeInset))
			}
			close.OnClick(func() {
				open.Set(false)
			})
		})
	}, opts)
}

// Header draws the title and description block: gap 8 (rhea: 6).
func Header(title, description string) ui.Element {
	tk := theme.TokensOf()
	gap := float32(8)
	if dialogRhea {
		gap = 6
	}
	e := ui.Column().Style(s.Gap(gap))
	e.Children(func() {
		if title != "" {
			ui.Text(title).Style(s.FontSize(16), s.FontWeight(500), s.FixedLineHeight(16), s.TextColor(tk.Foreground))
		}
		if description != "" {
			ui.Text(description).Style(s.FontSize(14), s.FixedLineHeight(20), s.TextColor(tk.MutedForeground))
		}
	})
	return e
}

// Footer spans the panel's padding and aligns actions to the logical end.
func Footer(content func()) ui.Element {
	tk := theme.TokensOf()
	e := ui.Row().Style(
		s.Gap(8), s.Justify(s.End), s.Wrap(true), s.NoShrink(true),
		s.Margin(0, -padding, -padding, -padding), s.Padding(padding),
		s.BorderColor(tk.Border), s.Background(theme.Over(tk.Popover, tk.Muted.Alpha(0.5))),
		s.BorderWidth(1, 0, 0, 0),
	)
	e.Children(content)
	return e
}
