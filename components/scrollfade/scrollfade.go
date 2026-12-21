// Package scrollfade is the shadcn/ui scroll-fade utility for MyGo: a scroll
// viewport with subtle edge fades at its top and bottom.
package scrollfade

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

type Props struct {
	Height   float32
	Width    float32
	FadeSize float32
}

// ScrollFade wraps content in a ScrollView with edge fade overlays.
func ScrollFade(p Props, content func()) ui.Element {
	fade := p.FadeSize
	if fade <= 0 {
		fade = 20
	}
	wrapAttrs := []s.Attr{s.Overflow(s.Clip)}
	if p.Height > 0 {
		wrapAttrs = append(wrapAttrs, s.Height(p.Height))
	}
	if p.Width > 0 {
		wrapAttrs = append(wrapAttrs, s.Width(p.Width))
	} else {
		wrapAttrs = append(wrapAttrs, s.Width(s.Fill))
	}
	wrap := ui.Box().Style(wrapAttrs...)
	wrap.Children(func() {
		sv := ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill))
		sv.Children(content)

		ui.Box().Style(
			s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Height(fade),
			s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Background.Alpha(0.55) })),
		)
		ui.Box().Style(
			s.Position(s.Absolute), s.Bottom(0), s.Left(0), s.Right(0), s.Height(fade),
			s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Background.Alpha(0.55) })),
		)
	})
	return wrap
}
