// Package calendar is the shadcn/ui Calendar for MyGo: the month grid built
// from primitives — ghost day buttons, range bands, week numbers, dropdown
// captions and Persian (Jalali) months. State lives in signals: date holds the
// single selection, RangeStart/End the range, Month the displayed month.
package calendar

import (
	"strconv"
	"time"

	"github.com/egoist/mygo/style"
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
	MonthOpen *ui.Signal[bool]
	YearOpen  *ui.Signal[bool]
}

// NewDropdownState creates an initialized DropdownState.
func NewDropdownState() *DropdownState {
	return &DropdownState{
		MonthOpen: ui.NewSignal(false),
		YearOpen:  ui.NewSignal(false),
	}
}

func (d *DropdownState) ensure() {
	if d.MonthOpen == nil {
		d.MonthOpen = ui.NewSignal(false)
	}
	if d.YearOpen == nil {
		d.YearOpen = ui.NewSignal(false)
	}
}

type Props struct {
	// Title names the calendar for assistive technology.
	Title string
	// Mode selects one day (Single) or a from/to span (Range).
	Mode Mode
	// Month is the displayed month; the arrows and dropdowns write it. With
	// nil the calendar shows the selected day's month, or today's.
	Month *ui.Signal[time.Time]
	// RangeStart and RangeEnd hold the range selection in Range mode; a zero
	// time means unset.
	RangeStart, RangeEnd *ui.Signal[time.Time]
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

// Calendar draws the month grid choosing date (Single) or the range behind
// p.RangeStart/End (Range); events arrive through the Props callbacks.
func Calendar(date *ui.Signal[time.Time], p Props) ui.Element {
	if (p.Locale == "ar" || p.Locale == "fa") && !direction.RTL() {
		return direction.Provider(direction.RightToLeft, func() { grid(date, p) })
	}
	return grid(date, p)
}

func grid(date *ui.Signal[time.Time], p Props) ui.Element {
	tk := theme.TokensOf()
	rtl := direction.RTL()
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
	width := float32(n)*7*cell + float32(n-1)*16 + 2*pad
	if p.ShowWeekNumber {
		width += float32(n) * cell
	}
	if p.Bordered {
		// The 1px border sits inside the width.
		width += 2
	}

	monthSig := p.Month
	if monthSig == nil {
		initMonth := time.Now()
		if date != nil && !date.Peek().IsZero() {
			initMonth = date.Peek()
		}
		monthSig = ui.NewSignal(initMonth)
	}

	st := p.Dropdowns
	if st == nil {
		st = NewDropdownState()
	} else {
		st.ensure()
	}

	rootAttrs := []style.Attr{style.Gap(16), style.Width(width), style.Padding(pad)}
	if p.Bordered {
		rootAttrs = append(rootAttrs,
			style.BorderWidth(1),
			style.BorderColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Border })),
			style.Radius(tk.Radius),
			style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Background })),
		)
	}
	root := ui.Column().Style(rootAttrs...)
	if p.Title != "" {
		root.Label(p.Title)
	}

	root.Children(func() {
		ui.Dynamic(func() {
			now := time.Now()
			base := monthSig.Get()
			if base.IsZero() {
				if date != nil && !date.Get().IsZero() {
					base = date.Get()
				} else {
					base = now
				}
			}
			var selDate time.Time
			if date != nil {
				selDate = date.Get()
			}
			var rs, re time.Time
			if p.RangeStart != nil {
				rs = p.RangeStart.Get()
			}
			if p.RangeEnd != nil {
				re = p.RangeEnd.Get()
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
				monthSig.Set(m)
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
			pick := func(d time.Time, outside bool) {
				if p.Disabled != nil && p.Disabled(d) {
					return
				}
				if p.Mode == Range {
					curRS, curRE := rs, re
					if p.RangeStart != nil {
						curRS = p.RangeStart.Peek()
					}
					if p.RangeEnd != nil {
						curRE = p.RangeEnd.Peek()
					}
					from, to := addToRange(d, curRS, curRE)
					if p.RangeStart != nil {
						p.RangeStart.Set(from)
					}
					if p.RangeEnd != nil {
						p.RangeEnd.Set(to)
					}
					if p.OnRange != nil {
						p.OnRange(from, to)
					}
				} else {
					if date != nil {
						date.Set(d)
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

			if n == 1 {
				nav := ui.Row().Style(style.Width(style.Fill), style.Height(cell), style.Align(style.Center))
				nav.Children(func() {
					navButton(rmd, cell, rtl, -1, shift, false)
					ui.Box().Style(style.Width(style.Fill), style.Height(cell), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
						caption(tk, rmd, loc, base, jy, jm, p, st, setMonth)
					})
					navButton(rmd, cell, rtl, 1, shift, false)
				})
				monthGrid(rmd, cell, loc, monthStart(0), now, selDate, rs, re, p, pick)
				return
			}
			// Several months sit side by side, as DayPicker's md:flex-row months:
			// each has its own caption row and grid, while the prev/next chevrons
			// overlay the caption row's outer ends (nav is absolute inset-x-0
			// top-0).
			captionRow := ui.Row().Style(style.Width(style.Fill), style.Height(cell), style.Align(style.Center), style.Position(style.Relative))
			captionRow.Children(func() {
				ui.Row().Style(style.Width(style.Fill), style.Height(cell), style.Align(style.Center), style.Gap(16)).Children(func() {
					for i := 0; i < n; i++ {
						m := monthStart(i)
						y, mo, _ := g2j(m)
						ui.Row().Style(style.Width(7*cell), style.Height(cell), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
							caption(tk, rmd, loc, m, y, mo, p, st, setMonth)
						})
					}
				})
				navButton(rmd, cell, rtl, -1, shift, true)
				navButton(rmd, cell, rtl, 1, shift, true)
			})
			ui.Row().Style(style.Gap(16), style.Align(style.Start)).Children(func() {
				for i := 0; i < n; i++ {
					monthGrid(rmd, cell, loc, monthStart(i), now, selDate, rs, re, p, pick)
				}
			})
		})
	})
	return root
}

// navButton draws one ghost chevron; dir -1 goes back, +1 forward. In RTL the
// chevrons mirror, as the reading direction flips which way months flow.
// Overlay places it absolutely at the start or end of a month caption row.
func navButton(rmd, cell float32, rtl bool, dir int, shift func(int), overlay bool) {
	attrs := []style.Attr{
		style.Width(cell), style.Height(cell), style.Align(style.Center), style.Justify(style.Center),
		style.Radius(rmd), style.Cursor(style.CursorPointer), style.Background(style.Transparent),
		style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground })),
		style.Hover(style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Accent }))),
	}
	if overlay {
		attrs = append(attrs, style.Position(style.Absolute), style.Top(0))
		if (dir < 0) != rtl {
			attrs = append(attrs, style.Left(0))
		} else {
			attrs = append(attrs, style.Right(0))
		}
	}
	b := ui.ButtonBase().Style(attrs...).FocusRing(false)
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
		ui.Icon(svg).Style(style.FontSize(16))
	})
	b.OnClick(func() {
		shift(dir)
	})
}

// caption draws the month header: the plain label, or the month and year
// dropdown triggers with their panels.
func caption(tk *theme.Tokens, rmd float32, loc locale, base time.Time, jy, jm int, p Props, st *DropdownState, setMonth func(time.Time)) {
	monthName := loc.months[int(base.Month())-1]
	year := base.Year()
	if loc.persian {
		monthName = loc.months[jm-1]
		year = jy
	}
	if p.Caption != Dropdown {
		ui.Text(monthName+" "+loc.digits(year)).Style(
			style.FontSize(14), style.FontWeight(500),
			style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground })),
			style.SingleLine(true),
		)
		return
	}
	// The docs' dropdown caption: the selected month (short, unless
	// LongMonths) and year as plain text triggers, gap 6, no chevron.
	if !p.LongMonths && !loc.persian {
		monthName = shortMonth(int(base.Month()))
	}
	ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
		monthTrigger := dropdownTrigger(rmd, monthName)
		captionPanel(tk, monthTrigger, st.MonthOpen, func() {
			ui.ScrollView().Style(style.MaxHeight(264), style.Gap(2)).Children(func() {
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
					captionItem(rmd, name, cur).OnClick(func() {
						st.MonthOpen.Set(false)
						if loc.persian {
							setMonth(j2g(jy, i, 1))
						} else {
							setMonth(time.Date(base.Year(), time.Month(i), 1, 0, 0, 0, 0, base.Location()))
						}
					})
				}
			})
		})
		yearTrigger := dropdownTrigger(rmd, loc.digits(year))
		captionPanel(tk, yearTrigger, st.YearOpen, func() {
			ui.ScrollView().Style(style.MaxHeight(240), style.Gap(2)).Children(func() {
				for y := year - 100; y <= year+10; y++ {
					y := y
					captionItem(rmd, loc.digits(y), y == year).OnClick(func() {
						st.YearOpen.Set(false)
						if loc.persian {
							setMonth(j2g(y, jm, 1))
						} else {
							setMonth(time.Date(y, base.Month(), 1, 0, 0, 0, 0, base.Location()))
						}
					})
				}
			})
		})
	})
}

func dropdownTrigger(rmd float32, label string) ui.Element {
	// caption label: h-6 (24), pl-1.5 pr-1 (6/4), gap-1 (4), 14px medium,
	// with a 14px muted chevron.
	// The docs' dropdown caption label: flex h-8 items-center gap-1 rounded-md
	// pr-1 pl-2 text-sm, with a 14px muted chevron.
	b := ui.ButtonBase().Style(
		style.Height(32), style.PaddingStart(8), style.PaddingEnd(4), style.Gap(4), style.Radius(rmd),
		style.Align(style.Center), style.Cursor(style.CursorPointer), style.Background(style.Transparent),
		style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground })),
		style.Hover(style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Accent }))),
	).FocusRing(false)
	b.Children(func() {
		ui.Text(label).Style(style.FontSize(14), style.FontWeight(500), style.SingleLine(true))
		ui.Icon(chevronDown).Style(
			style.FontSize(14),
			style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.MutedForeground })),
		)
	})
	return b
}

// captionPanel anchors a menu-style panel to trigger while open is true.
func captionPanel(tk *theme.Tokens, trigger ui.Element, open *ui.Signal[bool], content func()) {
	rtl := direction.RTL()
	trigger.OnClick(func() {
		open.Set(!open.Peek())
	})
	ui.PopoverBase(trigger, open, func(panel ui.Element) {
		if rtl {
			panel.Direction(ui.RightToLeft)
		}
		panel.Style(
			style.Gap(2), style.Padding(4), style.Radius(tk.Radius), style.MinWidth(120),
			style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Background })),
			style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground })),
			style.FontSize(14),
			style.BorderWidth(1),
			style.BorderColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground.Alpha(0.1) })),
			style.Shadow(
				style.BoxShadow{X: 0, Y: 10, Blur: 15, Spread: -3, Color: style.RGBA(0, 0, 0, 0.1)},
				style.BoxShadow{X: 0, Y: 4, Blur: 6, Spread: -4, Color: style.RGBA(0, 0, 0, 0.1)},
			),
		).Children(content)
	})
}

func captionItem(rmd float32, label string, current bool) ui.Element {
	attrs := []style.Attr{
		style.Width(style.Fill), style.Height(30), style.Padding(0, 8), style.Radius(rmd),
		style.Align(style.Center), style.Cursor(style.CursorPointer),
		style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground })),
		style.Hover(style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Accent }))),
	}
	if current {
		attrs = append(attrs, style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Accent })))
	} else {
		attrs = append(attrs, style.Background(style.Transparent))
	}
	b := ui.ButtonBase().Style(attrs...).FocusRing(false)
	b.Children(func() {
		ui.Text(label).Style(style.FontSize(14), style.SingleLine(true))
	})
	return b
}

// monthGrid draws the weekday header and the week rows of one month.
func monthGrid(rmd, cell float32, loc locale, first time.Time, now time.Time, selDate time.Time, rs, re time.Time, p Props, pick func(time.Time, bool)) {
	days := daysInMonth(first, loc)
	offset := (int(first.Weekday()) - loc.weekStart + 7) % 7
	rows := (offset + days + 6) / 7
	if p.FixedWeeks {
		rows = 6
	}
	start := first.AddDate(0, 0, -offset)
	muted := theme.Adaptive(func(t *theme.Tokens) style.Color { return t.MutedForeground })
	ui.Column().Style(style.Gap(8)).Children(func() {
		ui.Row().Children(func() {
			if p.ShowWeekNumber {
				ui.Box().Style(style.Width(cell))
			}
			// The weekday row is 22 high on a bordered calendar and 18 on the
			// plain one, as DayPicker's thead in the docs' examples.
			weekdayH := float32(18)
			if p.Bordered {
				weekdayH = 22
			}
			for i := 0; i < 7; i++ {
				ui.Box().Style(style.Width(cell), style.Height(weekdayH), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
					ui.Text(loc.weekdays[(loc.weekStart+i)%7]).Style(style.FontSize(12.8), style.TextColor(muted), style.SingleLine(true))
				})
			}
		})
		for w := 0; w < rows; w++ {
			rowStart := start.AddDate(0, 0, w*7)
			ui.Row().Children(func() {
				if p.ShowWeekNumber {
					_, wk := rowStart.AddDate(0, 0, (4-loc.weekStart+7)%7).ISOWeek()
					ui.Box().Style(style.Width(cell), style.Height(cell), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
						ui.Text(pad2(wk)).Style(style.FontSize(12.8), style.TextColor(muted), style.SingleLine(true))
					})
				}
				for i := 0; i < 7; i++ {
					d := rowStart.AddDate(0, 0, i)
					dayCell(rmd, cell, loc, first, d, now, selDate, rs, re, p, pick)
				}
			})
		}
	})
}

// dayCell draws one square day: the range band behind, the ghost button on
// top, and the optional price line.
func dayCell(rmd, cell float32, loc locale, first, d, now, selDate, rs, re time.Time, p Props, pick func(time.Time, bool)) {
	outside := !sameMonth(d, first, loc)
	selSingle := p.Mode == Single && !selDate.IsZero() && sameDay(d, selDate)
	rStart := p.Mode == Range && !rs.IsZero() && sameDay(d, rs)
	rEnd := p.Mode == Range && !re.IsZero() && sameDay(d, re)
	rMid := p.Mode == Range && !rs.IsZero() && !re.IsZero() && d.After(rs) && d.Before(re)
	band := rStart || rEnd || rMid
	today := sameDay(d, now)
	disabled := p.Disabled != nil && p.Disabled(d)
	strike := p.Strike != nil && p.Strike(d)

	col := (int(d.Weekday()) - loc.weekStart + 7) % 7
	leftEnd := rStart || col == 0
	rightEnd := rEnd || col == 6
	boxAttrs := []style.Attr{style.Width(cell), style.Height(cell)}
	switch {
	case band:
		br := bandRadius(rmd, leftEnd, rightEnd, rtlOf())
		boxAttrs = append(boxAttrs,
			style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Muted })),
			style.Radius(br[0], br[1], br[2], br[3]),
		)
	case today && !selSingle:
		boxAttrs = append(boxAttrs,
			style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Muted })),
			style.Radius(rmd),
		)
	}
	box := ui.Box().Style(boxAttrs...)

	sub := ""
	if p.DaySub != nil && !outside {
		sub = p.DaySub(d)
	}
	box.Children(func() {
		dayButton(rmd, loc, d, outside, strike, selSingle, rStart, rEnd, disabled, sub, pick)
	})
}

func dayButton(rmd float32, loc locale, d time.Time, outside, strike, selSingle, rStart, rEnd, disabled bool, sub string, pick func(time.Time, bool)) {
	fg := theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground })
	attrs := []style.Attr{
		style.Width(style.Fill), style.Height(style.Fill),
		style.Align(style.Center), style.Justify(style.Center),
		style.Radius(rmd), style.Cursor(style.CursorPointer),
	}
	switch {
	case selSingle || rStart || rEnd:
		fg = theme.Adaptive(func(t *theme.Tokens) style.Color { return t.PrimaryForeground })
		attrs = append(attrs, style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Primary })))
	case disabled:
		fg = theme.Adaptive(func(t *theme.Tokens) style.Color { return t.MutedForeground })
		attrs = append(attrs, style.Background(style.Transparent))
	case outside:
		fg = theme.Adaptive(func(t *theme.Tokens) style.Color { return t.MutedForeground.Alpha(0.5) })
		attrs = append(attrs, style.Background(style.Transparent))
	default:
		attrs = append(attrs, style.Background(style.Transparent))
	}
	if !selSingle && !rStart && !rEnd && !disabled {
		attrs = append(attrs, style.Hover(style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Accent }))))
	}
	if disabled && !strike {
		attrs = append(attrs, style.Opacity(0.5))
	}
	attrs = append(attrs, style.FocusVisible(
		style.BorderWidth(1),
		style.BorderColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Ring })),
		style.Shadow(style.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 3, Color: theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Ring.Alpha(0.5) })}),
	))

	b := ui.ButtonBase().Style(attrs...).FocusRing(false)
	if disabled {
		b.Disabled(true).DimDisabled(false)
	}
	b.Children(func() {
		if sub != "" {
			ui.Column().Style(style.Gap(1), style.Align(style.Center)).Children(func() {
				dayText(loc, d, fg, strike)
				ui.Text(sub).Style(style.FontSize(12), style.TextColor(fg), style.Opacity(0.7), style.SingleLine(true))
			})
		} else {
			dayText(loc, d, fg, strike)
		}
	})
	b.OnClick(func() {
		pick(d, outside)
	})
}

func dayText(loc locale, d time.Time, fg style.Color, strike bool) {
	attrs := []style.Attr{style.FontSize(14), style.TextColor(fg), style.SingleLine(true)}
	if strike {
		attrs = append(attrs, style.Strikethrough(true))
	}
	ui.Text(loc.dayLabel(d)).Style(attrs...)
}

// bandRadius rounds the pill's ends: the left pair when the run starts here,
// the right pair when it ends here; RTL mirrors the pairs.
func bandRadius(r float32, leftEnd, rightEnd, rtl bool) [4]float32 {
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
	return [4]float32{lp, rp, rp, lp}
}

func rtlOf() bool { return direction.RTL() }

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
