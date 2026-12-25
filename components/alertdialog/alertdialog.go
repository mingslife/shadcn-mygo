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
	// size="sm"; give the action buttons Grow(1) to split the footer.
	Small bool
	// Media draws a 24px SVG in a 40px muted tile, as AlertDialogMedia:
	// beside the title, or above it when Small.
	Media *ui.SVG
	// MediaDestructive tints the media tile with the destructive color,
	// as the docs' bg-destructive/10 dark:bg-destructive/20 override.
	MediaDestructive bool
	// DescriptionContent builds the description as inline content, as
	// shadcn's AlertDialogDescription children: a ui.RichText of runs,
	// links included. When set, it replaces description.
	DescriptionContent func()
}

// AlertDialog shows the confirmation while open is true; actions builds the
// footer's buttons (call open.Set(false) on a click). It fades in and out with
// its backdrop, as the Dialog does.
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
	// shadcn's ring-foreground/10 sits OUTSIDE the panel, over the dimmed
	// backdrop, so it reads darker than the backdrop. MyGo's border paints
	// inside the panel, over its own background: in light mode tk.Border
	// matches the dimmed white backdrop and vanishes, so darken it there to
	// keep the ring's contrast.
	border := theme.Adaptive(func(t *theme.Tokens) s.Color {
		if !t.Dark {
			return theme.Over(t.Background, t.Foreground.Alpha(0.2))
		}
		return t.Border
	})
	// Backdrop clicks do not dismiss an alert, as shadcn's AlertDialog;
	// Escape still closes it, as Cancel.
	modal.ShowWith(open, 0, func(panel ui.Element, away func() float32) {
		r := tk.Radius + 4 // rounded-xl
		// No shadow: nova's alert-dialog content carries only ring-1, unlike
		// the Dialog's shadow-lg.
		panel.Style(
			s.Width(width),
			s.MaxWidth(s.Percent(90)),
			s.Gap(16),
			s.Padding(16, 0, 0, 0),
			s.Radius(r),
			s.Overflow(s.Clip),
			s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Popover })),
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
				header(title, description, p)
			})
			if actions != nil {
				// The footer spans the panel's full width — the panel has no
				// horizontal padding of its own — muted and bordered above,
				// its corners clipped by the panel. Small splits it into two
				// equal halves (grid-cols-2); the default right-aligns its
				// buttons (sm:flex-row sm:justify-end).
				footerAttrs := []s.Attr{
					s.Gap(8), s.Width(s.Fill), s.Padding(16),
					s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return theme.Over(t.Popover, t.Muted.Alpha(0.5)) })),
					s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })),
					s.BorderWidth(1, 0, 0, 0),
				}
				if !p.Small {
					footerAttrs = append(footerAttrs, s.Justify(s.End))
				}
				footer := ui.Row().Style(footerAttrs...)
				footer.Children(actions)
			}
		})
	}, modal.Options{KeepOnOutside: true})
}

func header(title, description string, p Props) {
	text := func(centered bool) {
		colAttrs := []s.Attr{s.Gap(6), s.Grow(1)}
		if centered {
			colAttrs = append(colAttrs, s.Align(s.Center))
		}
		col := ui.Column().Style(colAttrs...)
		col.Children(func() {
			if title != "" {
				tAttrs := []s.Attr{
					s.FontSize(16), s.FontWeight(500), s.FixedLineHeight(24),
					s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
				}
				if centered {
					tAttrs = append(tAttrs, s.TextAlign(s.Center))
				}
				ui.Text(title).Style(tAttrs...)
			}
			if p.DescriptionContent != nil || description != "" {
				dAttrs := []s.Attr{
					s.FontSize(14), s.FixedLineHeight(20),
					s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
				}
				if centered {
					dAttrs = append(dAttrs, s.TextAlign(s.Center))
				}
				if p.DescriptionContent != nil {
					ui.RichText(func() { p.DescriptionContent() }).Style(dAttrs...)
				} else {
					ui.Text(description).Style(dAttrs...)
				}
			}
		})
	}
	if p.Small {
		// Centered stack: the media tile above the title.
		ui.Column().Style(s.Gap(6), s.Align(s.Center), s.Width(s.Fill)).Children(func() {
			if p.Media != nil {
				media(p)
			}
			text(true)
		})
		return
	}
	if p.Media != nil {
		// The tile spans the title's and description's lines at the leading edge.
		ui.Row().Style(s.Gap(16), s.Width(s.Fill)).Children(func() {
			media(p)
			text(false)
		})
		return
	}
	text(false)
}

func media(p Props) {
	bg := theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Muted })
	fg := theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })
	if p.MediaDestructive {
		bg = theme.Adaptive(func(t *theme.Tokens) s.Color {
			alpha := float32(0.1)
			if t.Dark {
				alpha = 0.2
			}
			return theme.Over(t.Popover, t.Destructive.Alpha(alpha))
		})
		fg = theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Destructive })
	}
	tk := theme.TokensOf()
	// rounded-md (tk.Radius - 2) and mb-2, as the nova media tile.
	ui.Row().Style(
		s.Width(40), s.Height(40), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
		s.Radius(tk.Radius-2), s.Background(bg), s.MarginBottom(8),
	).Children(func() {
		ui.Icon(p.Media).Style(s.FontSize(24), s.TextColor(fg))
	})
}
