// Package input is the shadcn/ui Input for MyGo: a single-line text field
// bound to the caller's string signal.
package input

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

type Props struct {
	// Placeholder shows in muted text while the value is empty.
	Placeholder string
	// Disabled fades the field to 50% and stops it responding.
	Disabled bool
	// ReadOnly keeps the value from being edited, as the share link dialog.
	ReadOnly bool
	// Invalid rings the field with the destructive color, as aria-invalid.
	Invalid bool
	// Password hides what the field holds, as type="password".
	Password bool
	// File draws a file chooser button and the name in value. Handle OnClick
	// on the returned element and update value after choosing a file, e.g.
	// with mygo.Dialog.Open on platforms that support it.
	File bool
}

var transition = &ui.Transition{
	Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.CubicBezier(0.4, 0, 0.2, 1)},
	Colors:    true,
}

// Input draws a text field editing value.
func Input(value *ui.Signal[string], p Props) ui.Element {
	tk := theme.TokensOf()
	if p.File {
		return fileInput(value, p)
	}
	bg := theme.Adaptive(func(t *theme.Tokens) s.Color {
		if p.Disabled {
			if t.Dark {
				return theme.Over(t.Background, t.Input.Alpha(0.8))
			}
			return theme.Over(t.Background, t.Input.Alpha(0.5))
		}
		if t.Dark {
			return theme.Over(t.Background, t.Input.Alpha(0.3))
		}
		return s.Transparent
	})
	border := theme.Adaptive(func(t *theme.Tokens) s.Color {
		if p.Invalid {
			if t.Dark {
				return theme.Over(t.Background, t.Destructive.Alpha(0.5))
			}
			return t.Destructive
		}
		return t.Input
	})
	attrs := []s.Attr{
		s.Height(32),
		s.Padding(0, 10, 0, 10),
		s.Radius(tk.Radius),
		s.FontSize(14),
		s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
		s.Background(bg),
		s.BorderWidth(1),
		s.BorderColor(border),
		ui.Animate(transition),
	}
	if p.Invalid {
		attrs = append(attrs, s.Shadow(s.BoxShadow{Spread: 3, Color: theme.Adaptive(func(t *theme.Tokens) s.Color {
			if t.Dark {
				return t.Destructive.Alpha(0.4)
			}
			return t.Destructive.Alpha(0.2)
		})}))
	}
	if !p.Disabled {
		attrs = append(attrs, s.Focused(
			s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color {
				if p.Invalid {
					if t.Dark {
						return theme.Over(t.Background, t.Destructive.Alpha(0.5))
					}
					return t.Destructive
				}
				return t.Ring
			})),
			s.Shadow(s.BoxShadow{Spread: 3, Color: theme.Adaptive(func(t *theme.Tokens) s.Color {
				if p.Invalid {
					if t.Dark {
						return t.Destructive.Alpha(0.4)
					}
					return t.Destructive.Alpha(0.2)
				}
				return t.Ring.Alpha(0.5)
			})}),
		))
	}

	e := ui.TextInputBase(value)
	e.Style(attrs...).FocusRing(false).Invalid(p.Invalid)
	if p.Placeholder != "" {
		e.Placeholder(p.Placeholder)
	}
	if p.Password {
		e.Password(true)
	}
	if p.Disabled {
		e.Disabled(true)
	}
	if p.ReadOnly {
		e.ReadOnly(true)
	}
	return e.Element
}

// fileInput draws the native file input's look: a bordered field holding a
// "Choose File" segment and the chosen file's name, "No file chosen" while
// value is empty. The returned button reports clicks to the caller.
func fileInput(value *ui.Signal[string], p Props) ui.Element {
	tk := theme.TokensOf()
	bg := theme.Adaptive(func(t *theme.Tokens) s.Color {
		if t.Dark {
			return theme.Over(t.Background, t.Input.Alpha(0.3))
		}
		return s.Transparent
	})
	border := theme.Adaptive(func(t *theme.Tokens) s.Color {
		if p.Invalid {
			if t.Dark {
				return theme.Over(t.Background, t.Destructive.Alpha(0.5))
			}
			return t.Destructive
		}
		return t.Input
	})
	attrs := []s.Attr{
		s.Height(32),
		s.Justify(s.Start),
		s.Align(s.Center),
		s.Gap(8),
		s.PaddingStart(3),
		s.PaddingEnd(10),
		s.Radius(tk.Radius),
		s.BorderWidth(1),
		s.BorderColor(border),
		s.Background(bg),
		s.FontSize(14),
		s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
		s.NoShrink(true),
	}
	if p.Invalid {
		attrs = append(attrs, s.Shadow(s.BoxShadow{Spread: 3, Color: theme.Adaptive(func(t *theme.Tokens) s.Color {
			if t.Dark {
				return t.Destructive.Alpha(0.4)
			}
			return t.Destructive.Alpha(0.2)
		})}))
	}
	if !p.Disabled {
		attrs = append(attrs, s.Focused(
			s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color {
				if p.Invalid {
					if t.Dark {
						return theme.Over(t.Background, t.Destructive.Alpha(0.5))
					}
					return t.Destructive
				}
				return t.Ring
			})),
			s.Shadow(s.BoxShadow{Spread: 3, Color: theme.Adaptive(func(t *theme.Tokens) s.Color {
				if p.Invalid {
					if t.Dark {
						return t.Destructive.Alpha(0.4)
					}
					return t.Destructive.Alpha(0.2)
				}
				return t.Ring.Alpha(0.5)
			})}),
		))
	}
	e := ui.ButtonBase().Style(attrs...).FocusRing(false).Invalid(p.Invalid)
	if p.Disabled {
		e.Disabled(true)
	}
	e.Children(func() {
		btn := ui.Row().Style(
			s.Height(24), s.Align(s.Center), s.Justify(s.Center),
			s.Padding(0, 8, 0, 8), s.Radius(tk.Radius-2),
			s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return theme.Over(t.Background, t.Muted.Alpha(0.5)) })),
			s.BorderWidth(1), s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Input })),
			s.NoShrink(true),
		)
		btn.Children(func() {
			ui.Text("Choose File").Style(s.FontSize(13), s.SingleLine(true))
		})
		ui.Text(func() string {
			if name := value.Get(); name != "" {
				return name
			}
			return "No file chosen"
		}).Style(
			s.FontSize(13), s.SingleLine(true),
			s.TextColor(func() s.Color {
				if value.Get() == "" {
					return theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })
				}
				return theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })
			}),
		)
	})
	return e
}
