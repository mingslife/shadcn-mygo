package calendar

import (
	"strconv"
	"time"
)

// locale holds the names and reading direction of one calendar language.
// weekdays and months are indexed from Sunday / January; weekStart names the
// first column (0 = Sunday, 6 = Saturday).
type locale struct {
	weekStart int
	months    [12]string
	weekdays  [7]string
	persian   bool
}

func localeOf(code string) locale {
	switch code {
	case "ar":
		return locale{
			weekStart: 0,
			months: [12]string{"يناير", "فبراير", "مارس", "أبريل", "مايو", "يونيو",
				"يوليو", "أغسطس", "سبتمبر", "أكتوبر", "نوفمبر", "ديسمبر"},
			weekdays: [7]string{"أحد", "اثنين", "ثلاثاء", "أربعاء", "خميس", "جمعة", "سبت"},
		}
	case "fa":
		return locale{
			weekStart: 6,
			persian:   true,
			months: [12]string{"فروردین", "اردیبهشت", "خرداد", "تیر", "مرداد", "شهریور",
				"مهر", "آبان", "آذر", "دی", "بهمن", "اسفند"},
			weekdays: [7]string{"ی", "د", "س", "چ", "پ", "ج", "ش"},
		}
	default:
		return locale{
			weekStart: 0,
			months: [12]string{"January", "February", "March", "April", "May", "June",
				"July", "August", "September", "October", "November", "December"},
			weekdays: [7]string{"Su", "Mo", "Tu", "We", "Th", "Fr", "Sa"},
		}
	}
}

// digits spells a number in the locale's numerals.
func (l locale) digits(v int) string {
	s := strconv.Itoa(v)
	if !l.persian {
		return s
	}
	out := make([]rune, 0, len(s))
	for _, r := range s {
		if r >= '0' && r <= '9' {
			r = '۰' + (r - '0')
		}
		out = append(out, r)
	}
	return string(out)
}

// dayLabel spells one day number in the locale's calendar and numerals.
func (l locale) dayLabel(d time.Time) string {
	if l.persian {
		_, _, jd := g2j(d)
		return l.digits(jd)
	}
	return strconv.Itoa(d.Day())
}

func shortMonth(m int) string {
	return [...]string{"Jan", "Feb", "Mar", "Apr", "May", "Jun",
		"Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}[m-1]
}

// addJMonth steps whole Persian months, keeping the year in range.
func addJMonth(jy, jm, d int) (int, int) {
	m := jm - 1 + d
	y := jy + m/12
	m = m % 12
	if m < 0 {
		m += 12
		y--
	}
	return y, m + 1
}
