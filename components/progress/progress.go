// Package progress is the shadcn/ui Progress for MyGo: a rounded track
// filling toward a value between 0 and 100, animating as the value moves.
package progress

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

var fill = ui.Animation{Duration: 300 * time.Millisecond, Ease: ui.CubicBezier(0.4, 0, 0.2, 1)}

func staticFloat[V ui.FloatValue](v V) (float64, bool) {
	switch x := any(v).(type) {
	case float64:
		return x, true
	case float32:
		return float64(x), true
	case int:
		return float64(x), true
	default:
		return 0, false
	}
}

func readFloat[V ui.FloatValue](v V) float64 {
	switch x := any(v).(type) {
	case float64:
		return x
	case float32:
		return float64(x)
	case int:
		return float64(x)
	case func() float64:
		return x()
	case *ui.Signal[float64]:
		return x.Get()
	case *ui.Memo[float64]:
		return x.Get()
	case *ui.Async[float64]:
		return x.Get()
	default:
		return 0
	}
}

// Progress draws the bar at value percent (0..100). Width comes from the
// caller (s.Width(s.Fill) or s.Width(...)); the track is 8 DIPs tall.
func Progress[V ui.FloatValue](value V) ui.Element {
	tk := theme.TokensOf()
	track := ui.Box().Style(s.Height(8), s.Radius(999), s.Background(theme.Over(tk.Background, tk.Primary.Alpha(0.2))), s.NoShrink(true))
	if sv, ok := staticFloat(value); ok {
		pct := float32(max(0, min(100, sv)))
		track.Children(func() {
			ui.Box().Style(
				s.Height(s.Fill),
				s.Radius(999),
				s.Background(tk.Primary),
				s.Width(s.Percent(pct)),
			)
		})
		return track
	}
	w := ui.AnimateTo(func() float32 {
		return float32(max(0, min(100, readFloat(value))))
	}, fill)
	track.Children(func() {
		ui.Box().Style(
			s.Height(s.Fill),
			s.Radius(999),
			s.Background(tk.Primary),
			s.Width(func() s.Length { return s.Percent(w.Get()) }),
		)
	})
	return track
}
