// Package kbd is the shadcn/ui Kbd for MyGo: a key cap in a muted box, and a
// group of them for a combination like ⌘K.
package kbd

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/internal/addonmark"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Props configures the key cap.
type Props struct {
	// InTooltip dresses the cap for a tooltip: a translucent background and
	// the tooltip's own text color, as in-data-[slot=tooltip-content].
	InTooltip bool
}

// Kbd draws the key cap.
func Kbd(c *ui.Context, label string) ui.Element {
	return KbdWith(c, label, Props{})
}

// KbdWith is Kbd with Props.
func KbdWith(c *ui.Context, label string, p Props) ui.Element {
	addonmark.Kbd()
	tk := theme.TokensOf(c)
	bg, fg := tk.Muted, tk.MutedForeground
	if p.InTooltip {
		// On the tooltip's surface the cap is a faint wash of the page
		// background with the background color as its text.
		bg, fg = tk.Background.Alpha(0.2), tk.Background
		if tk.Dark {
			bg = tk.Background.Alpha(0.1)
		}
	}
	e := ui.Row(c).Center().Height(20).MinWidth(20).PaddingX(4).Radius(tk.Radius - 4).
		Background(bg).Shrink(0)
	e.Children(func() {
		ui.Text(c, label).SingleLine().FontSize(12).FontWeight(500).TextColor(fg)
	})
	return e
}

// Group draws the caps of a combination side by side, gap 4; build Kbd and
// any separators (a "+") inside content.
func Group(c *ui.Context, content func()) ui.Element {
	e := ui.Row(c).Center().Gap(4)
	e.Children(content)
	return e
}
