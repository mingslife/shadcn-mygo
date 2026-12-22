// Package datepicker is the shadcn/ui Date Picker for MyGo: a button showing
// the chosen day that opens a calendar in a popover.
package datepicker

import (
	"time"

	s "github.com/egoist/mygo/style"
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

// Picker shows date (or placeholder) on an outline button, opening a
// calendar below while open is true; choosing a day sets date and closes it.
func Picker(date *ui.Signal[time.Time], open *ui.Signal[bool], p Props) ui.Element {
	placeholder := p.Placeholder
	if placeholder == "" {
		placeholder = "Pick a date"
	}
	labelFn := func() string {
		d := date.Get()
		if !d.IsZero() {
			return d.Format("January 2, 2006")
		}
		return placeholder
	}
	trigger := button.Button("", button.ButtonProps{
		Variant: button.Outline,
		Title:   p.Title,
	}).Style(s.Justify(s.Start), s.MinWidth(224), s.FontWeight(400), s.Padding(0, 10, 0, 8))
	trigger.Children(func() {
		ui.Icon(glyph).Style(s.FontSize(16))
		ui.Text(labelFn).Style(s.SingleLine(true))
	})
	if p.Title == "" {
		trigger.Label(labelFn)
	}

	// Browsing months must not change the selection. Start each new
	// popover at the selected month (or today for an empty picker).
	month := ui.NewSignal(date.Peek())
	ui.Watch(open.Get, func(isOpen, _ bool) {
		if !isOpen {
			month.Set(date.Peek())
		}
	})
	popover.Popover(trigger, open, popover.Props{Padding: 8}, func() {
		calendar.Calendar(date, calendar.Props{
			Month: month,
			Flush: true,
			OnSelect: func(time.Time) {
				open.Set(false)
			},
		})
	})
	return trigger
}
