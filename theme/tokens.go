// Package theme is the shared shadcn/ui foundation for components: the
// semantic tokens (neutral base color, new-york-v4), light/dark application,
// and color math. Call Apply at the top of each view, then read colors with
// TokensOf.
package theme

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Tokens are the shadcn semantic colors (neutral base color, new-york-v4),
// converted from the theme's oklch CSS variables. Radius is --radius in px;
// components use rounded-md = Radius-2.
type Tokens struct {
	Dark                           bool
	Background, Foreground         s.Color
	Card                           s.Color
	Popover                        s.Color
	Primary, PrimaryForeground     s.Color
	Secondary, SecondaryForeground s.Color
	Muted, MutedForeground         s.Color
	Accent, AccentForeground       s.Color
	Destructive                    s.Color
	Border, Input, Ring            s.Color
	// Sidebar is --sidebar: the column's own surface, off the content's.
	Sidebar s.Color
	// Chart holds --chart-1..5: the default series colors.
	Chart  [5]s.Color
	Radius float32
}

var lightTokens = Tokens{
	Background:          OKLCH(1, 0, 0),
	Foreground:          OKLCH(0.145, 0, 0),
	Card:                OKLCH(1, 0, 0),
	Popover:             OKLCH(1, 0, 0),
	Primary:             OKLCH(0.205, 0, 0),
	PrimaryForeground:   OKLCH(0.985, 0, 0),
	Secondary:           OKLCH(0.97, 0, 0),
	SecondaryForeground: OKLCH(0.205, 0, 0),
	Muted:               OKLCH(0.97, 0, 0),
	MutedForeground:     OKLCH(0.556, 0, 0),
	Accent:              OKLCH(0.97, 0, 0),
	AccentForeground:    OKLCH(0.205, 0, 0),
	Destructive:         OKLCH(0.577, 0.245, 27.325),
	Border:              OKLCH(0.922, 0, 0),
	Input:               OKLCH(0.922, 0, 0),
	Ring:                OKLCH(0.708, 0, 0),
	Sidebar:             OKLCH(0.985, 0, 0),
	Chart: [5]s.Color{
		OKLCH(0.646, 0.222, 41.116),
		OKLCH(0.6, 0.118, 184.704),
		OKLCH(0.398, 0.07, 227.392),
		OKLCH(0.828, 0.189, 84.429),
		OKLCH(0.769, 0.188, 70.08),
	},
	Radius: 10,
}

var darkTokens = Tokens{
	Dark:                true,
	Background:          OKLCH(0.145, 0, 0),
	Foreground:          OKLCH(0.985, 0, 0),
	Card:                OKLCH(0.205, 0, 0),
	Popover:             OKLCH(0.205, 0, 0),
	Primary:             OKLCH(0.922, 0, 0),
	PrimaryForeground:   OKLCH(0.205, 0, 0),
	Secondary:           OKLCH(0.269, 0, 0),
	SecondaryForeground: OKLCH(0.985, 0, 0),
	Muted:               OKLCH(0.269, 0, 0),
	MutedForeground:     OKLCH(0.708, 0, 0),
	Accent:              OKLCH(0.269, 0, 0),
	AccentForeground:    OKLCH(0.985, 0, 0),
	Destructive:         OKLCH(0.704, 0.191, 22.216),
	Border:              OKLCH(1, 0, 0).Alpha(0.10),
	Input:               OKLCH(1, 0, 0).Alpha(0.15),
	Ring:                OKLCH(0.556, 0, 0),
	Sidebar:             OKLCH(0.205, 0, 0),
	Chart: [5]s.Color{
		OKLCH(0.488, 0.243, 264.376),
		OKLCH(0.696, 0.17, 162.48),
		OKLCH(0.769, 0.188, 70.08),
		OKLCH(0.627, 0.265, 303.9),
		OKLCH(0.645, 0.246, 16.439),
	},
	Radius: 10,
}

// Light returns a copy of the light tokens.
func Light() Tokens { return lightTokens }

// Dark returns a copy of the dark tokens.
func Dark() Tokens { return darkTokens }

var lightTheme, darkTheme = themeOf(&lightTokens), themeOf(&darkTokens)

func themeOf(t *Tokens) *ui.Theme {
	selection := t.Primary.Alpha(0.2)
	scrollbar := t.Foreground.Alpha(0.32)
	if t.Dark {
		selection = t.Primary.Alpha(0.3)
	}
	return &ui.Theme{
		Dark:           t.Dark,
		Background:     t.Background,
		Surface:        t.Secondary,
		SurfaceHover:   t.Accent,
		Border:         t.Border,
		Text:           t.Foreground,
		TextMuted:      t.MutedForeground,
		Accent:         t.Primary,
		AccentText:     t.PrimaryForeground,
		Danger:         t.Destructive,
		Selection:      selection,
		Focus:          t.Ring.Alpha(0.5),
		FocusRingWidth: 3,
		Scrollbar:      scrollbar,
		TooltipDelay:   -1, // show at once, as shadcn's delayDuration=0
		Radius:         t.Radius - 2,
		FontSize:       14,
	}
}

// Apply makes the frame use the shadcn light or dark theme, following the
// system appearance. Call it at the top of each view.
func Apply() {
	ui.Current().SetThemes(lightTheme, darkTheme)
}

// Adaptive returns a color that follows light/dark appearance unless inside
// a WithTokens override, in which case it returns the override's color.
func Adaptive(pick func(*Tokens) s.Color) s.Color {
	if t, ok := tokenOverrides[ui.Untrack(func() *ui.Theme { return ui.Current().Theme() })]; ok {
		cp := *t
		return pick(&cp)
	}
	l, d := lightTokens, darkTokens
	return s.LightDark(pick(&l), pick(&d))
}

// tokenOverrides holds the scoped token sets of the WithTokens builds in
// flight, keyed by the ui.Theme their children build under.
var tokenOverrides = map[*ui.Theme]*Tokens{}

// WithTokens builds content under a recolored token set, as the docs' themed
// previews: components built inside read the override through TokensOf.
func WithTokens(t Tokens, content func()) ui.Element {
	th := themeOf(&t)
	tokenOverrides[th] = &t
	e := ui.Themed(th)
	e.Children(content)
	delete(tokenOverrides, th)
	return e
}

// TokensOf returns a copy of the tokens matching the frame's appearance, or
// the WithTokens override the caller builds under.
func TokensOf() *Tokens {
	c := ui.Current()
	th := ui.Untrack(func() *ui.Theme { return c.Theme() })
	if t, ok := tokenOverrides[th]; ok {
		cp := *t
		return &cp
	}
	if th.Dark {
		t := darkTokens
		return &t
	}
	t := lightTokens
	return &t
}

// Over composites top onto opaque base, as CSS bg-color/alpha over the page.
func Over(base, top s.Color) s.Color {
	return base.Mix(s.RGB(top.R, top.G, top.B), float32(top.A)/255)
}
