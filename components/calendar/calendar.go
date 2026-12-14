// Package calendar is the shadcn/ui Calendar for MyGo: a month grid choosing
// *date, on the Calendar primitive with shadcn's rounding and padding.
package calendar

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

type Props struct {
	// Title names the calendar for assistive technology.
	Title string
}

// Calendar draws a month choosing *date; Changed reports a new day. With no
// day chosen yet it shows the current month, and writing *date only when the
// user picks a day keeps the empty state from becoming today's date.
func Calendar(c *ui.Context, date *time.Time, p Props) ui.Element {
	tk := theme.TokensOf(c)
	shown := *date
	if shown.IsZero() {
		shown = time.Now()
	}
	start := shown
	e := ui.Calendar(c, &shown).Padding(8).Radius(tk.Radius).
		Border(1, tk.Border).Background(tk.Background)
	if p.Title != "" {
		e.Label(p.Title)
	}
	if !shown.Equal(start) {
		*date = shown
	}
	return e
}
