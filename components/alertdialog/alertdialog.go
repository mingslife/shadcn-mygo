// Package alertdialog is the shadcn/ui Alert Dialog for MyGo: a small modal
// asking to confirm an action, on the Dialog's frosted backdrop.
package alertdialog

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/internal/modal"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Props shapes the dialog beyond the title and description.
type Props struct {
	// Small narrows the dialog (320 vs 384) and centers its header, as
	// size="sm"; give the action buttons s.Grow(1) to split the footer.
	Small bool
	// Media draws a 24px SVG in a 40px muted tile, as AlertDialogMedia:
	// beside the title, or above it when Small.
	Media *ui.SVG
	// MediaDestructive tints the media tile with the destructive color,
	// as the docs' bg-destructive/10 text-destructive override.
	MediaDestructive bool
}

// AlertDialog shows the confirmation while open is true; actions builds the
// footer's buttons (call open.Set(false) on a click).
func AlertDialog(open *ui.Signal[bool], title, description string, actions func()) {
	With(open, title, description, actions, Props{})
}

// With is AlertDialog with Props: a smaller centered dialog, a media tile.
func With(open *ui.Signal[bool], title, description string, actions func(), p Props) {
	tk := theme.TokensOf()
	width := float32(384)
	if p.Small {
		width = 320
	}
	border := theme.Adaptive(func(t *theme.Tokens) s.Color {
		if !t.Dark {
			return theme.Over(t.Background, t.Foreground.Alpha(0.2))
		}
		return t.Border
	})
	modal.ShowWith(open, 0, func(panel ui.Element, away func() float32) {
		r := tk.Radius + 4 // rounded-xl
		panel.Style(
			s.Width(width),
			s.MaxWidth(s.Percent(90)),
			s.Gap(16),
			s.Padding(16, 0, 0, 0),
			s.Radius(r),
			s.Overflow(s.Clip),
			s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Background })),
			s.BorderWidth(1),
			s.BorderColor(border),
			s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
			s.FontSize(14),
		)
		modal.SetOpacity(panel, away)
		modal.SetZoom(panel, away)
		panel.Label(title)
		panel.Children(func() {
			ui.Column().Style(s.Padding(0, 16, 0, 16), s.Width(s.Fill)).Children(func() {
				header(tk, title, description, p)
			})
			if actions != nil {
				footerAttrs := []s.Attr{
					s.Gap(8),
					s.Width(s.Fill),
					s.Padding(16),
					s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return theme.Over(t.Background, t.Muted.Alpha(0.5)) })),
					s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })),
					s.BorderWidth(1, 0, 0, 0),
				}
				if !p.Small {
					footerAttrs = append(footerAttrs, s.Justify(s.End))
				}
				ui.Row().Style(footerAttrs...).Children(actions)
			}
		})
	}, modal.Options{KeepOnOutside: true})
}

func header(tk *theme.Tokens, title, description string, p Props) {
	text := func(centered bool) {
		colAttrs := []s.Attr{s.Gap(6), s.Grow(1)}
		if centered {
			colAttrs = append(colAttrs, s.Align(s.Center))
		}
		ui.Column().Style(colAttrs...).Children(func() {
			if title != "" {
				tAttrs := []s.Attr{s.FontSize(16), s.FontWeight(500), s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground }))}
				if centered {
					tAttrs = append(tAttrs, s.TextAlign(s.Center))
				}
				ui.Text(title).Style(tAttrs...)
			}
			if description != "" {
				dAttrs := []s.Attr{s.FontSize(14), s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground }))}
				if centered {
					dAttrs = append(dAttrs, s.TextAlign(s.Center))
				}
				ui.Text(description).Style(dAttrs...)
			}
		})
	}
	if p.Small {
		ui.Column().Style(s.Gap(6), s.Align(s.Center), s.Width(s.Fill)).Children(func() {
			if p.Media != nil {
				media(tk, p)
			}
			text(true)
		})
		return
	}
	if p.Media != nil {
		ui.Row().Style(s.Gap(16), s.Width(s.Fill)).Children(func() {
			media(tk, p)
			text(false)
		})
		return
	}
	text(false)
}

func media(tk *theme.Tokens, p Props) {
	bg := theme.Adaptive(func(t *theme.Tokens) s.Color {
		if p.MediaDestructive {
			return theme.Over(t.Background, t.Destructive.Alpha(0.1))
		}
		return t.Muted
	})
	fg := theme.Adaptive(func(t *theme.Tokens) s.Color {
		if p.MediaDestructive {
			return t.Destructive
		}
		return t.Foreground
	})
	ui.Row().Style(s.Width(40), s.Height(40), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(tk.Radius), s.Background(bg)).Children(func() {
		ui.Icon(p.Media).Style(s.FontSize(24), s.TextColor(fg))
	})
}
