// Package datepicker is the shadcn/ui Date Picker for MyGo: a button showing
// the chosen day that opens a calendar in a popover.
package datepicker

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/button"
	"github.com/mingslife/shadcn-mygo/components/calendar"
	"github.com/mingslife/shadcn-mygo/components/popover"
)

type Props struct {
	// Placeholder shows while no day is chosen.
	Placeholder string
	// Title names the trigger for assistive technology.
	Title string
}

var glyph = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M8 2v4"/><path d="M16 2v4"/><rect width="18" height="18" x="3" y="4" rx="2"/><path d="M3 10h18"/></svg>`))

// Picker shows *date (or placeholder) on an outline button, opening a
// calendar below while *open; choosing a day sets *date and closes it.
func Picker(c *ui.Context, date *time.Time, open *bool, p Props) ui.Element {
	label := p.Placeholder
	if label == "" {
		label = "Pick a date"
	}
	if !date.IsZero() {
		label = date.Format("January 2, 2006")
	}
	trigger := button.Button(c, label, button.ButtonProps{
		Variant: button.Outline,
		Icon:    glyph,
		Title:   p.Title,
	})
	trigger.Justify(ui.Start).MinWidth(224).FontWeight(400)
	if p.Title == "" {
		trigger.Label(label)
	}

	// Browsing months must not change the selection. Start each new
	// popover at the selected month (or today for an empty picker).
	month := ui.Local(trigger, "month", func() time.Time { return *date })
	if !*open {
		*month = *date
	}
	popover.Popover(c, trigger, open, popover.Props{Padding: 8}, func() {
		calendar.Calendar(c, date, calendar.Props{
			Month: month, Flush: true,
			OnSelect: func(time.Time) { *open = false },
		})
	})
	return trigger
}
