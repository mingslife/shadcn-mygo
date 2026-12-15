// Package attachment is the shadcn/ui Attachment for MyGo: a file card
// with an icon or thumbnail, a title and a size line, states for uploading
// and errors, and a remove action.
package attachment

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/spinner"
	"github.com/mingslife/shadcn-mygo/theme"
)

// State is the file's progress.
type State int

const (
	// Done is a settled file.
	Done State = iota
	// Idle is an empty slot, drawn with a dashed edge.
	Idle
	// Uploading spins in the media box.
	Uploading
	// Processing spins as the file is read.
	Processing
	// Error tints the card with the destructive color.
	Error
)

// Props configures the card.
type Props struct {
	Title       string
	Description string
	// Icon draws in the media box; nil shows a generic file glyph.
	Icon  *ui.SVG
	State State
	// Small draws the compact card.
	Small bool
	// Removable shows the × action on hover; the click reports through
	// Attachment's second result.
	Removable bool
}

// Group lays the cards on a row, gap 12.
func Group(c *ui.Context, content func()) ui.Element {
	e := ui.Row(c).Gap(12).FillWidth()
	e.Children(content)
	return e
}

// Attachment draws the file card; removed reports the × click.
func Attachment(c *ui.Context, p Props) (ui.Element, bool) {
	tk := theme.TokensOf(c)
	pad, media, radius := float32(8), float32(40), tk.Radius+4
	if p.Small {
		pad, media, radius = 6, 32, tk.Radius+2
	}
	e := ui.Row(c).AlignItems(ui.Center).Gap(8).Padding(pad, 10).
		Radius(radius).Background(tk.Background).MinWidth(160).Shrink(0)
	border := tk.Border
	if p.State == Error {
		border = tk.Destructive.Alpha(0.3)
	}
	if p.State == Idle {
		e.Draw(func(pt *ui.Painter, r ui.Rect) {
			pt.StrokeDashed(ui.Rect{X: r.X + 0.5, Y: r.Y + 0.5, W: r.W - 1, H: r.H - 1},
				border, radius, 1)
		})
	} else {
		e.Border(1, border)
	}
	if e.Hovered() && p.State != Idle {
		e.Background(tk.Muted.Alpha(0.5))
	}
	removed := false
	e.Children(func() {
		m := ui.Row(c).Size(media, media).Center().Radius(tk.Radius - 2).
			Background(tk.Muted).Shrink(0)
		iconColor := tk.Foreground
		if p.State == Error {
			m.Background(tk.Destructive.Alpha(0.1))
			iconColor = tk.Destructive
		}
		m.Children(func() {
			switch p.State {
			case Uploading, Processing:
				spinner.Spinner(c)
			default:
				icon := p.Icon
				if icon == nil {
					icon = fileIcon
				}
				ui.Icon(c, icon).FontSize(16).TextColor(iconColor)
			}
		})
		col := ui.Column(c).Gap(2).Grow(1).MinWidth(0)
		col.Children(func() {
			ui.Text(c, p.Title).SingleLine().Ellipsis("…").FontSize(14).FontWeight(500).
				TextColor(tk.Foreground)
			if p.Description != "" {
				dc := tk.MutedForeground
				if p.State == Error {
					dc = tk.Destructive.Alpha(0.8)
				}
				ui.Text(c, p.Description).SingleLine().Ellipsis("…").FontSize(12).
					TextColor(dc)
			}
		})
		if p.Removable && e.Hovered() {
			x := ui.Row(c).Size(24, 24).Center().Radius(tk.Radius - 4).
				Cursor(ui.CursorPointer).FocusRing(false).Shrink(0).Label("Remove")
			if x.Hovered() {
				x.Background(tk.Muted)
			}
			x.Children(func() {
				ui.Icon(c, xIcon).FontSize(14).TextColor(tk.MutedForeground)
			})
			removed = x.Clicked()
		}
	})
	return e, removed
}

var (
	fileIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/></svg>`))
	xIcon    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M18 6 6 18"/><path d="m6 6 12 12"/></svg>`))
)
