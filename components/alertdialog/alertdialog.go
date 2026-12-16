// Package alertdialog is the shadcn/ui Alert Dialog for MyGo: a small modal
// asking to confirm an action, on the Dialog's frosted backdrop.
package alertdialog

import (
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
	// as the docs' bg-destructive/10 text-destructive override.
	MediaDestructive bool
}

// AlertDialog shows the confirmation while *open; actions builds the footer's
// buttons (set *open = false on a click). It fades in and out with its
// backdrop, as the Dialog does.
func AlertDialog(c *ui.Context, open *bool, title, description string, actions func()) ui.Element {
	return With(c, open, title, description, actions, Props{})
}

// With is AlertDialog with Props: a smaller centered dialog, a media tile.
func With(c *ui.Context, open *bool, title, description string, actions func(), p Props) ui.Element {
	tk := theme.TokensOf(c)
	width := float32(384)
	if p.Small {
		width = 320
	}
	// shadcn's ring-foreground/10 sits OUTSIDE the panel, over the dimmed
	// backdrop, so it reads darker than the backdrop. MyGo's border paints
	// inside the panel, over its own background: in light mode tk.Border
	// matches the dimmed white backdrop and vanishes, so darken it there to
	// keep the ring's contrast.
	border := tk.Border
	if !tk.Dark {
		border = theme.Over(tk.Background, tk.Foreground.Alpha(0.2))
	}
	// Backdrop clicks do not dismiss an alert, as shadcn's AlertDialog;
	// Escape still closes it, as Cancel.
	return modal.ShowWith(c, open, 0, func(panel ui.Element, away float32) {
		r := tk.Radius + 4 // rounded-xl
		// No shadow: nova's alert-dialog content carries only ring-1, unlike
		// the Dialog's shadow-lg.
		panel.Width(width).MaxWidthPercent(90).Gap(16).Padding(16, 0, 0, 0).
			Radius(r).Clip().Background(tk.Background).
			Border(1, border).TextColor(tk.Foreground).FontSize(14)
		modal.SetOpacity(panel, away)
		modal.SetZoom(panel, away)
		panel.Label(title)
		panel.Children(func() {
			ui.Column(c).PaddingX(16).FillWidth().Children(func() {
				header(c, tk, title, description, p)
			})
			if actions != nil {
				// The footer spans the panel's full width — the panel has no
				// horizontal padding of its own — muted and bordered above,
				// its corners clipped by the panel. Small splits it into two
				// equal halves (grid-cols-2); the default right-aligns its
				// buttons (sm:flex-row sm:justify-end).
				footer := ui.Row(c).Gap(8).FillWidth().Padding(16).
					Background(theme.Over(tk.Background, tk.Muted.Alpha(0.5))).
					BorderWidth(1, 0, 0, 0).BorderColor(tk.Border)
				if !p.Small {
					footer.Justify(ui.End)
				}
				footer.Children(actions)
			}
		})
	}, modal.Options{KeepOnOutside: true})
}

func header(c *ui.Context, tk *theme.Tokens, title, description string, p Props) {
	text := func(centered bool) {
		col := ui.Column(c).Gap(6).Grow(1)
		if centered {
			col.AlignItems(ui.Center)
		}
		col.Children(func() {
			if title != "" {
				t := ui.Text(c, title).FontSize(16).FontWeight(500).TextColor(tk.Foreground)
				if centered {
					t.TextAlign(ui.Center)
				}
			}
			if description != "" {
				d := ui.Text(c, description).FontSize(14).TextColor(tk.MutedForeground)
				if centered {
					d.TextAlign(ui.Center)
				}
			}
		})
	}
	if p.Small {
		// Centered stack: the media tile above the title.
		ui.Column(c).Gap(6).AlignItems(ui.Center).FillWidth().Children(func() {
			if p.Media != nil {
				media(c, tk, p)
			}
			text(true)
		})
		return
	}
	if p.Media != nil {
		// The tile spans the title's and description's lines at the leading edge.
		ui.Row(c).Gap(16).FillWidth().Children(func() {
			media(c, tk, p)
			text(false)
		})
		return
	}
	text(false)
}

func media(c *ui.Context, tk *theme.Tokens, p Props) {
	bg, fg := tk.Muted, tk.Foreground
	if p.MediaDestructive {
		bg = theme.Over(tk.Background, tk.Destructive.Alpha(0.1))
		fg = tk.Destructive
	}
	ui.Row(c).Size(40, 40).Shrink(0).Center().Radius(tk.Radius).Background(bg).Children(func() {
		ui.Icon(c, p.Media).FontSize(24).TextColor(fg)
	})
}
