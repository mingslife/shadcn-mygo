// Package calendar is the shadcn/ui Calendar for MyGo: the month grid built
// from primitives — ghost day buttons, range bands, week numbers, dropdown
// captions and Persian (Jalali) months — in immediate mode. State lives behind
// the caller's variables: *date holds the single selection, RangeStart/End the
// range, Month the displayed month (set it to let the arrows navigate).
package calendar

import (
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/direction"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Mode picks single-day or range selection, as DayPicker's mode.
type Mode int

const (
	Single Mode = iota
	Range
)

// Caption picks the month header: a plain label or month/year dropdowns.
type Caption int

const (
	Label Caption = iota
	Dropdown
)

// DropdownState holds the open flags of the caption's month and year
// dropdowns; pass one when Caption is Dropdown.
type DropdownState struct {
	MonthOpen bool
	YearOpen  bool
}

type Props struct {
	// Title names the calendar for assistive technology.
	Title string
	// Mode selects one day (Single) or a from/to span (Range).
	Mode Mode
	// Month is the displayed month; the arrows and dropdowns write it. With
	// nil the calendar shows the selected day's month, or today's.
	Month *time.Time
	// RangeStart and RangeEnd hold the range selection in Range mode; a zero
	// time means unset.
	RangeStart, RangeEnd *time.Time
	// NumberOfMonths draws side-by-side months (default 1).
	NumberOfMonths int
	// Caption picks the label or dropdown month header.
	Caption Caption
	// Dropdowns holds the caption dropdowns' open flags.
	Dropdowns *DropdownState
	// ShowWeekNumber adds the ISO week column before each row.
	ShowWeekNumber bool
	// FixedWeeks always draws six rows, keeping the height steady.
	FixedWeeks bool
	// CellSize sets the square day cell (default 28, as --cell-size).
	CellSize float32
	// Padding sets the grid's inner padding (default 8, as p-2).
	Padding float32
	// Flush drops the inner padding entirely, as className p-0 inside a Card.
	Flush bool
	// Bordered draws the rounded-lg border and background surface.
	Bordered bool
	// Locale picks month and weekday names: "en" (default), "ar" or "fa";
	// ar and fa lay the grid right to left, fa on the Persian calendar.
	Locale string
	// Disabled reports days that cannot be picked; they fade to half.
	Disabled func(time.Time) bool
	// Strike reports days drawn with a line through them at full strength,
	// as the booked-dates example.
	Strike func(time.Time) bool
	// DaySub adds a small second line under a day, as the price example;
	// returning "" skips it. Outside days never show it.
	DaySub func(time.Time) string
	// LongMonths spells dropdown months in full ("December"), not "Dec".
	LongMonths bool
	// OnSelect reports a picked day in Single mode.
	OnSelect func(time.Time)
	// OnRange reports the new span in Range mode.
	OnRange func(start, end time.Time)
	// OnMonth reports a month change from the arrows or dropdowns.
	OnMonth func(time.Time)
}

var (
	chevronLeft  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m15 18-6-6 6-6"/></svg>`))
	chevronRight = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m9 18 6-6-6-6"/></svg>`))
	chevronDown  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m6 9 6 6 6-6"/></svg>`))
)

// Calendar draws the month grid choosing *date (Single) or the range behind
// p.RangeStart/End (Range); events arrive through the Props callbacks.
func Calendar(c *ui.Context, date *time.Time, p Props) ui.Element {
	if (p.Locale == "ar" || p.Locale == "fa") && !direction.RTL(c) {
		return direction.Provider(c, direction.RightToLeft, func() { grid(c, date, p) })
	}
	return grid(c, date, p)
}

func grid(c *ui.Context, date *time.Time, p Props) ui.Element {
	tk := theme.TokensOf(c)
	rtl := direction.RTL(c)
	loc := localeOf(p.Locale)
	cell := p.CellSize
	if cell <= 0 {
		cell = 28
	}
	pad := p.Padding
	if pad <= 0 {
		pad = 8
	}
	if p.Flush {
		pad = 0
	}
	rmd := tk.Radius - 2
	n := p.NumberOfMonths
	if n < 1 {
		n = 1
	}
	now := time.Now()
	base := now
	if p.Month != nil && !p.Month.IsZero() {
		base = *p.Month
	} else if date != nil && !date.IsZero() {
		base = *date
	}
	jy, jm, _ := g2j(base)
	monthStart := func(i int) time.Time {
		if loc.persian {
			y, m := addJMonth(jy, jm, i)
			return j2g(y, m, 1)
		}
		return time.Date(base.Year(), base.Month()+time.Month(i), 1, 0, 0, 0, 0, base.Location())
	}
	setMonth := func(m time.Time) {
		if p.Month != nil {
			*p.Month = m
		}
		if p.OnMonth != nil {
			p.OnMonth(m)
		}
	}
	shift := func(d int) {
		if loc.persian {
			y, m := addJMonth(jy, jm, d)
			setMonth(j2g(y, m, 1))
			return
		}
		setMonth(time.Date(base.Year(), base.Month()+time.Month(d), 1, 0, 0, 0, 0, base.Location()))
	}

	var rs, re time.Time
	if p.RangeStart != nil {
		rs = *p.RangeStart
	}
	if p.RangeEnd != nil {
		re = *p.RangeEnd
	}
	pick := func(d time.Time, outside bool) {
		if p.Disabled != nil && p.Disabled(d) {
			return
		}
		if p.Mode == Range {
			from, to := addToRange(d, rs, re)
			if p.RangeStart != nil {
				*p.RangeStart = from
			}
			if p.RangeEnd != nil {
				*p.RangeEnd = to
			}
			if p.OnRange != nil {
				p.OnRange(from, to)
			}
		} else {
			if date != nil {
				*date = d
			}
			if p.OnSelect != nil {
				p.OnSelect(d)
			}
		}
		if outside {
			if loc.persian {
				y, m, _ := g2j(d)
				setMonth(j2g(y, m, 1))
			} else {
				setMonth(time.Date(d.Year(), d.Month(), 1, 0, 0, 0, 0, d.Location()))
			}
		}
	}

	root := ui.Column(c).Gap(16)
	width := float32(n)*7*cell + float32(n-1)*16 + 2*pad
	if p.ShowWeekNumber {
		width += float32(n) * cell
	}
	root.Width(width)
	root.Children(func() {
		nav := ui.Row(c).FillWidth().Height(cell).AlignItems(ui.Center)
		nav.Children(func() {
			navButton(c, tk, rmd, cell, rtl, -1, shift)
			if n == 1 {
				ui.Box(c).FillWidth().Height(cell).Center().Children(func() {
					caption(c, tk, rmd, loc, base, jy, jm, p, setMonth)
				})
			} else {
				ui.Box(c).FillWidth()
			}
			navButton(c, tk, rmd, cell, rtl, 1, shift)
		})
		if n == 1 {
			monthGrid(c, tk, rmd, cell, loc, monthStart(0), now, date, rs, re, p, pick)
			return
		}
		ui.Row(c).Gap(16).AlignItems(ui.Start).Children(func() {
			for i := 0; i < n; i++ {
				m := monthStart(i)
				ui.Column(c).Gap(16).Children(func() {
					y, mo, _ := g2j(m)
					ui.Row(c).FillWidth().Height(cell).Center().Children(func() {
						caption(c, tk, rmd, loc, m, y, mo, p, setMonth)
					})
					monthGrid(c, tk, rmd, cell, loc, m, now, date, rs, re, p, pick)
				})
			}
		})
	})
	root.Padding(pad)
	if p.Bordered {
		root.Border(1, tk.Border).Radius(tk.Radius).Background(tk.Background)
	}
	if p.Title != "" {
		root.Label(p.Title)
	}
	return root
}

// navButton draws one ghost chevron; dir -1 goes back, +1 forward. In RTL the
// chevrons mirror, as the reading direction flips which way months flow.
func navButton(c *ui.Context, tk *theme.Tokens, rmd, cell float32, rtl bool, dir int, shift func(int)) {
	b := ui.ButtonBase(c).Width(cell).Height(cell).Center().Radius(rmd).
		Cursor(ui.CursorPointer).FocusRing(false).Background(ui.Transparent).
		TextColor(tk.Foreground)
	if b.Hovered() {
		b.Background(tk.Accent)
	}
	if dir < 0 {
		b.Label("Previous month")
	} else {
		b.Label("Next month")
	}
	svg := chevronLeft
	if dir > 0 {
		svg = chevronRight
	}
	if rtl {
		if dir > 0 {
			svg = chevronLeft
		} else {
			svg = chevronRight
		}
	}
	b.Children(func() {
		ui.Icon(c, svg).FontSize(16)
	})
	if b.Clicked() {
		shift(dir)
	}
}

// caption draws the month header: the plain label, or the month and year
// dropdown triggers with their panels.
func caption(c *ui.Context, tk *theme.Tokens, rmd float32, loc locale, base time.Time, jy, jm int, p Props, setMonth func(time.Time)) {
	monthName := loc.months[int(base.Month())-1]
	year := base.Year()
	if loc.persian {
		monthName = loc.months[jm-1]
		year = jy
	}
	if p.Caption != Dropdown {
		ui.Text(c, monthName+" "+loc.digits(year)).FontSize(14).FontWeight(500).
			TextColor(tk.Foreground).SingleLine()
		return
	}
	st := p.Dropdowns
	if st == nil {
		st = &DropdownState{}
	}
	ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
		monthTrigger := dropdownTrigger(c, tk, rmd, monthName)
		captionPanel(c, tk, monthTrigger, &st.MonthOpen, func() {
			ui.Scroll(c).MaxHeight(264).Gap(2).Children(func() {
				for i := 1; i <= 12; i++ {
					i := i
					name := loc.months[i-1]
					if !p.LongMonths && !loc.persian {
						name = shortMonth(i)
					}
					cur := i == int(base.Month())
					if loc.persian {
						cur = i == jm
					}
					if captionItem(c, tk, rmd, name, cur).Clicked() {
						if loc.persian {
							setMonth(j2g(jy, i, 1))
						} else {
							setMonth(time.Date(base.Year(), time.Month(i), 1, 0, 0, 0, 0, base.Location()))
						}
						st.MonthOpen = false
					}
				}
			})
		})
		yearTrigger := dropdownTrigger(c, tk, rmd, loc.digits(year))
		captionPanel(c, tk, yearTrigger, &st.YearOpen, func() {
			ui.Scroll(c).MaxHeight(240).Gap(2).Children(func() {
				for y := year - 100; y <= year+10; y++ {
					y := y
					if captionItem(c, tk, rmd, loc.digits(y), y == year).Clicked() {
						if loc.persian {
							setMonth(j2g(y, jm, 1))
						} else {
							setMonth(time.Date(y, base.Month(), 1, 0, 0, 0, 0, base.Location()))
						}
						st.YearOpen = false
					}
				}
			})
		})
	})
}

func dropdownTrigger(c *ui.Context, tk *theme.Tokens, rmd float32, label string) ui.Element {
	b := ui.ButtonBase(c).Height(24).Padding(0, 4, 0, 6).Gap(4).Radius(rmd).
		AlignItems(ui.Center).Cursor(ui.CursorPointer).FocusRing(false).
		Background(ui.Transparent).TextColor(tk.Foreground)
	if b.Hovered() {
		b.Background(tk.Accent)
	}
	b.Children(func() {
		ui.Text(c, label).FontSize(14).FontWeight(500).SingleLine()
		ui.Icon(c, chevronDown).FontSize(14).TextColor(tk.MutedForeground)
	})
	return b
}

// captionPanel anchors a menu-style panel to trigger while *open.
func captionPanel(c *ui.Context, tk *theme.Tokens, trigger ui.Element, open *bool, content func()) {
	if trigger.Clicked() {
		*open = !*open
	}
	ui.PopoverBase(c, trigger, open, func(panel ui.Element) {
		panel.Gap(2).Padding(4).Radius(tk.Radius).MinWidth(120).
			Background(tk.Background).TextColor(tk.Foreground).FontSize(14).
			Border(1, tk.Foreground.Alpha(0.1)).
			Shadow(0, 10, 15, -3, ui.RGBA(0, 0, 0, 0.1)).
			Shadow(0, 4, 6, -4, ui.RGBA(0, 0, 0, 0.1))
		panel.Children(content)
	})
}

func captionItem(c *ui.Context, tk *theme.Tokens, rmd float32, label string, current bool) ui.Element {
	b := ui.ButtonBase(c).FillWidth().Height(30).Padding(0, 8).Radius(rmd).
		AlignItems(ui.Center).Cursor(ui.CursorPointer).FocusRing(false).
		Background(ui.Transparent).TextColor(tk.Foreground)
	if current || b.Hovered() {
		b.Background(tk.Accent)
	}
	b.Children(func() {
		ui.Text(c, label).FontSize(14).SingleLine()
	})
	return b
}

// monthGrid draws the weekday header and the week rows of one month.
func monthGrid(c *ui.Context, tk *theme.Tokens, rmd, cell float32, loc locale, first time.Time, now time.Time, date *time.Time, rs, re time.Time, p Props, pick func(time.Time, bool)) {
	days := daysInMonth(first, loc)
	offset := (int(first.Weekday()) - loc.weekStart + 7) % 7
	rows := (offset + days + 6) / 7
	if p.FixedWeeks {
		rows = 6
	}
	start := first.AddDate(0, 0, -offset)
	ui.Column(c).Gap(8).Children(func() {
		ui.Row(c).Children(func() {
			if p.ShowWeekNumber {
				ui.Box(c).Width(cell)
			}
			for i := 0; i < 7; i++ {
				ui.Box(c).Width(cell).Center().Children(func() {
					ui.Text(c, loc.weekdays[(loc.weekStart+i)%7]).FontSize(12.8).
						TextColor(tk.MutedForeground).SingleLine()
				})
			}
		})
		for w := 0; w < rows; w++ {
			rowStart := start.AddDate(0, 0, w*7)
			ui.Row(c).Children(func() {
				if p.ShowWeekNumber {
					// ISO week of the row's Thursday, as react-day-picker numbers
					// weeks: the row owning Jan 1 is week 01, not the Sunday's week.
					_, wk := rowStart.AddDate(0, 0, (4-loc.weekStart+7)%7).ISOWeek()
					ui.Box(c).Width(cell).Height(cell).Center().Children(func() {
						ui.Text(c, pad2(wk)).FontSize(12.8).TextColor(tk.MutedForeground).SingleLine()
					})
				}
				for i := 0; i < 7; i++ {
					d := rowStart.AddDate(0, 0, i)
					dayCell(c, tk, rmd, cell, loc, first, d, now, date, rs, re, p, pick)
				}
			})
		}
	})
}

// dayCell draws one square day: the range band behind, the ghost button on
// top, and the optional price line.
func dayCell(c *ui.Context, tk *theme.Tokens, rmd, cell float32, loc locale, first, d, now time.Time, date *time.Time, rs, re time.Time, p Props, pick func(time.Time, bool)) {
	outside := !sameMonth(d, first, loc)
	selSingle := p.Mode == Single && date != nil && !date.IsZero() && sameDay(d, *date)
	rStart := p.Mode == Range && !rs.IsZero() && sameDay(d, rs)
	rEnd := p.Mode == Range && !re.IsZero() && sameDay(d, re)
	rMid := p.Mode == Range && !rs.IsZero() && !re.IsZero() && d.After(rs) && d.Before(re)
	band := rStart || rEnd || rMid
	today := sameDay(d, now)
	disabled := p.Disabled != nil && p.Disabled(d)
	strike := p.Strike != nil && p.Strike(d)

	// The band reads as one rounded pill per row: round where the run meets a
	// row edge or a range end, square where it runs on inside the row.
	col := (int(d.Weekday()) - loc.weekStart + 7) % 7
	leftEnd := rStart || col == 0
	rightEnd := rEnd || col == 6
	box := ui.Box(c).Width(cell).Height(cell)
	switch {
	case band:
		box.Background(tk.Muted)
		box.Radius(bandRadius(rmd, leftEnd, rightEnd, rtlOf(c))...)
	case today && !selSingle:
		box.Background(tk.Muted).Radius(rmd)
	}

	fg0 := tk.Foreground
	switch {
	case selSingle || rStart || rEnd:
		fg0 = tk.PrimaryForeground
	case disabled:
		fg0 = tk.MutedForeground
	case outside:
		fg0 = tk.MutedForeground.Alpha(0.5)
	}
	sub := ""
	if p.DaySub != nil && !outside {
		sub = p.DaySub(d)
	}
	box.Children(func() {
		dayButton(c, tk, rmd, loc, d, fg0, outside, strike, selSingle, rStart, rEnd, band, disabled, sub, pick)
	})
}

func dayButton(c *ui.Context, tk *theme.Tokens, rmd float32, loc locale, d time.Time, fg0 ui.Color, outside, strike, selSingle, rStart, rEnd, band, disabled bool, sub string, pick func(time.Time, bool)) {
	b := ui.ButtonBase(c).FillWidth().FillHeight().Center().Radius(rmd).
		Cursor(ui.CursorPointer).FocusRing(false).Background(ui.Transparent)
	fg := fg0
	switch {
	case selSingle || rStart || rEnd:
		b.Background(tk.Primary)
		fg = tk.PrimaryForeground
	case disabled:
		fg = tk.MutedForeground
	case outside:
		fg = tk.MutedForeground.Alpha(0.5)
	}
	if b.Hovered() && !selSingle && !rStart && !rEnd && !disabled {
		b.Background(tk.Accent)
	}
	if rStart || rEnd {
		// Live shadcn rounds the picked ends on all four corners, the band
		// pill showing in the notches beside them.
		b.Radius(rmd)
	}
	if disabled {
		b.Disabled(true).DimDisabled(false)
		if !strike {
			b.Opacity(0.5)
		}
	}
	if b.FocusVisible() {
		b.Border(1, tk.Ring).Shadow(0, 0, 0, 3, tk.Ring.Alpha(0.5))
	}
	b.Children(func() {
		if sub != "" {
			ui.Column(c).Gap(1).AlignItems(ui.Center).Children(func() {
				dayText(c, loc, d, fg, strike)
				ui.Text(c, sub).FontSize(12).TextColor(fg).Opacity(0.7).SingleLine()
			})
		} else {
			dayText(c, loc, d, fg, strike)
		}
	})
	if b.Clicked() {
		pick(d, outside)
	}
}

func dayText(c *ui.Context, loc locale, d time.Time, fg ui.Color, strike bool) {
	t := ui.Text(c, loc.dayLabel(d)).FontSize(14).TextColor(fg).SingleLine()
	if strike {
		t.Strikethrough()
	}
}

// bandRadius rounds the pill's ends: the left pair when the run starts here,
// the right pair when it ends here; RTL mirrors the pairs.
func bandRadius(r float32, leftEnd, rightEnd, rtl bool) []float32 {
	lp, rp := float32(0), float32(0)
	if leftEnd {
		lp = r
	}
	if rightEnd {
		rp = r
	}
	if rtl {
		lp, rp = rp, lp
	}
	return []float32{lp, rp, rp, lp}
}

func rtlOf(c *ui.Context) bool { return direction.RTL(c) }

// addToRange extends or restarts the span, as react-day-picker's range mode.
func addToRange(d, from, to time.Time) (time.Time, time.Time) {
	if from.IsZero() {
		return d, time.Time{}
	}
	if to.IsZero() {
		if sameDay(d, from) {
			return from, time.Time{}
		}
		if d.Before(from) {
			return d, from
		}
		return from, d
	}
	return d, time.Time{}
}

func sameDay(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}

func sameMonth(a, b time.Time, loc locale) bool {
	if loc.persian {
		ay, am, _ := g2j(a)
		by, bm, _ := g2j(b)
		return ay == by && am == bm
	}
	ay, am, _ := a.Date()
	by, bm, _ := b.Date()
	return ay == by && am == bm
}

func daysInMonth(first time.Time, loc locale) int {
	if loc.persian {
		jy, jm, _ := g2j(first)
		return jMonthDays(jy, jm)
	}
	return time.Date(first.Year(), first.Month()+1, 0, 0, 0, 0, 0, first.Location()).Day()
}

func pad2(v int) string {
	s := strconv.Itoa(v)
	if len(s) < 2 {
		return "0" + s
	}
	return s
}
