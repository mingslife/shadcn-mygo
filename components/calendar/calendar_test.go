package calendar

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestJalaliConversion(t *testing.T) {
	d := time.Date(2025, time.June, 12, 0, 0, 0, 0, time.Local)
	jy, jm, jd := g2j(d)
	if jy != 1404 || jm != 3 || jd != 22 {
		t.Fatalf("g2j(2025-06-12) = %d/%d/%d, want 1404/3/22", jy, jm, jd)
	}
	back := j2g(jy, jm, jd)
	if !sameDay(back, d) {
		t.Fatalf("j2g round trip = %v, want %v", back, d)
	}
	if got := j2g(1404, 1, 1); got.Year() != 2025 || got.Month() != time.March || got.Day() != 21 {
		t.Fatalf("j2g(1404/1/1) = %v, want 2025-03-21", got)
	}
	if n := jMonthDays(1403, 12); n != 30 {
		t.Fatalf("Esfand 1403 = %d days, want 30", n)
	}
	if n := jMonthDays(1404, 12); n != 29 {
		t.Fatalf("Esfand 1404 = %d days, want 29", n)
	}
}

func TestAddToRange(t *testing.T) {
	d1 := time.Date(2026, time.January, 10, 0, 0, 0, 0, time.Local)
	d2 := d1.AddDate(0, 0, 4)
	from, to := addToRange(d1, time.Time{}, time.Time{})
	if !sameDay(from, d1) || !to.IsZero() {
		t.Fatalf("first pick = %v..%v, want %v..zero", from, to, d1)
	}
	from, to = addToRange(d2, from, to)
	if !sameDay(from, d1) || !sameDay(to, d2) {
		t.Fatalf("second pick = %v..%v, want %v..%v", from, to, d1, d2)
	}
	from, to = addToRange(d1.AddDate(0, 0, -2), from, to)
	if !sameDay(from, d1.AddDate(0, 0, -2)) || !to.IsZero() {
		t.Fatalf("third pick restarts: %v..%v", from, to)
	}
}

type harness struct {
	t     *testing.T
	tt    *ui.Tester
	date  *ui.Signal[time.Time]
	month *ui.Signal[time.Time]
	rs    *ui.Signal[time.Time]
	re    *ui.Signal[time.Time]
}

func newHarness(t *testing.T, mode Mode) *harness {
	h := &harness{
		t:     t,
		date:  ui.NewSignal(time.Date(2026, time.December, 14, 0, 0, 0, 0, time.Local)),
		month: ui.NewSignal(time.Date(2026, time.December, 1, 0, 0, 0, 0, time.Local)),
		rs:    ui.NewSignal(time.Date(2026, time.December, 10, 0, 0, 0, 0, time.Local)),
		re:    ui.NewSignal(time.Date(2026, time.December, 14, 0, 0, 0, 0, time.Local)),
	}
	h.tt = ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
			Calendar(h.date, Props{
				Mode: mode, Month: h.month, Bordered: true,
				RangeStart: h.rs, RangeEnd: h.re,
			})
		})
	}, 400, 400)
	return h
}

func (h *harness) click(name string) {
	h.t.Helper()
	if err := h.tt.Click(name); err != nil {
		h.t.Fatalf("click %q: %v; texts %q", name, err, h.tt.Texts())
	}
}

func TestSingleSelectAndNav(t *testing.T) {
	h := newHarness(t, Single)
	h.click("15")
	if h.date.Get().Day() != 15 {
		t.Fatalf("select day = %v, want 15", h.date.Get())
	}
	h.click("Previous month")
	if h.month.Get().Month() != time.November {
		t.Fatalf("prev month = %v, want November", h.month.Get())
	}
	h.click("Next month")
	h.click("Next month")
	if h.month.Get().Month() != time.January || h.month.Get().Year() != 2027 {
		t.Fatalf("next months = %v, want January 2027", h.month.Get())
	}
}

func TestRangeSelect(t *testing.T) {
	h := newHarness(t, Range)
	h.click("20")
	if !sameDay(h.rs.Get(), time.Date(2026, time.December, 20, 0, 0, 0, 0, time.Local)) || !h.re.Get().IsZero() {
		t.Fatalf("range restart = %v..%v, want 20..zero", h.rs.Get(), h.re.Get())
	}
	h.click("24")
	if h.re.Get().Day() != 24 {
		t.Fatalf("range end = %v, want 24", h.re.Get())
	}
}

func TestPersianGridLabels(t *testing.T) {
	d := time.Date(2025, time.June, 12, 0, 0, 0, 0, time.Local)
	h := &harness{
		t:     t,
		date:  ui.NewSignal(d),
		month: ui.NewSignal(d),
	}
	h.tt = ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
			Calendar(h.date, Props{Month: h.month, Locale: "fa", Bordered: true})
		})
	}, 400, 400)
	texts := h.tt.Texts()
	want := map[string]bool{"خرداد ۱۴۰۴": false, "۲۲": false, "ش": false}
	for _, s := range texts {
		if _, ok := want[s]; ok {
			want[s] = true
		}
	}
	for s, seen := range want {
		if !seen {
			t.Fatalf("Persian grid missing %q; texts %q", s, texts)
		}
	}
}
