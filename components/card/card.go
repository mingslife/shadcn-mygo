// Package card is the shadcn/ui Card for MyGo: a rounded surface with a 1px
// ring, holding a header (title + description), content and an optional
// muted footer. Compose the parts inside Card's content closure.
package card

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Props configures the card, as shadcn's size and --card-spacing.
type Props struct {
	// Small tightens the spacing to 12 (size="sm"; default 16).
	Small bool
	// Spacing overrides the section gap and part inset (--card-spacing),
	// in DIPs; 0 uses the size's default.
	Spacing float32
}

func spacingOf(p Props) float32 {
	if p.Spacing > 0 {
		return p.Spacing
	}
	if p.Small {
		return 12
	}
	return 16
}

// spacings is the build-time stack of open cards' --card-spacing: the parts
// built inside a card's closure read the innermost one, as CSS variables
// inherit. Pushed around the content closure, so nesting works.
var spacings []float32

func spacing() float32 {
	if n := len(spacings); n > 0 {
		return spacings[n-1]
	}
	return 16
}

// Card opens the card column; build Header/Content/Footer inside content.
// Clip cuts the children to the card's rounded box, as CSS overflow-hidden,
// so a flush Footer follows the bottom corners.
func Card(content func()) ui.Element {
	return With(Props{}, content)
}

// With is Card with Props: a smaller card or custom spacing.
func With(p Props, content func()) ui.Element {
	tk := theme.TokensOf()
	s := spacingOf(p)
	// cn-card: bg-card, text-card-foreground, rounded-xl, ring-1
	// foreground/10 (a spread shadow, so it takes no layout).
	e := ui.Column().Style(style.Gap(s), style.Padding(s, 0, s, 0), style.Radius(tk.Radius+4), style.Overflow(style.Clip), style.Background(tk.Card), style.Shadow(style.BoxShadow{Spread: 1, Color: theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground.Alpha(0.1) })}), style.TextColor(tk.Foreground), style.FontSize(14), style.NoShrink(true))
	spacings = append(spacings, s)
	e.Children(content)
	spacings = spacings[:len(spacings)-1]
	return e
}

// Header draws the title and description block, padded to the card's edge.
// The description is regular weight muted text.
func Header(title, description string) ui.Element {
	return HeaderAction(title, description, nil)
}

// HeaderAction is Header with an action element factory (e.g. a Sign Up
// link button) placed at the title row's trailing edge, as CardAction.
func HeaderAction(title, description string, action func()) ui.Element {
	tk := theme.TokensOf()
	s := spacing()
	titleEl := func() {
		if title != "" {
			// text-base leading-snug (1.375)
			ui.Text(title).Style(style.FontSize(16), style.LineHeight(1.375), style.FontWeight(500), style.TextColor(tk.Foreground))
		}
	}
	descEl := func() {
		if description != "" {
			ui.Text(description).Style(style.FontSize(14), style.FixedLineHeight(20), style.FontWeight(400), style.TextColor(tk.MutedForeground))
		}
	}
	e := ui.Column().Style(style.Padding(0, s, 0, s))
	if action == nil {
		e.Style(style.Gap(4))
		e.Children(func() {
			titleEl()
			descEl()
		})
		return e
	}
	// CardHeader is a grid: has-data-[slot=card-action]:grid-cols-[1fr_auto].
	// Title and description stack in the first column, so the description wraps
	// before the action, which starts at the top of the second column
	// (col-start-2 row-span-2 row-start-1 self-start).
	e.Children(func() {
		ui.Row().Style(style.Align(style.Start), style.Gap(4)).Children(func() {
			ui.Column().Style(style.Grow(1), style.Gap(4), style.MinWidth(0)).Children(func() {
				titleEl()
				descEl()
			})
			ui.Row().Children(action)
		})
	})
	return e
}

// Content opens the padded content block.
func Content(content func()) ui.Element {
	e := ui.Column().Style(style.Padding(0, spacing(), 0, spacing()))
	e.Children(content)
	return e
}

// ContentEdge is Content without the horizontal inset: edge-to-edge content,
// as -mx-(--card-spacing) on CardContent.
func ContentEdge(content func()) ui.Element {
	e := ui.Column()
	e.Children(content)
	return e
}

// Footer draws a muted, top-bordered block flush with the card's bottom;
// the card drops its own bottom padding when a footer is last, so pass
// Footer as the final child and give Card PaddingY only on top via
// WithFooter.
func Footer(content func()) ui.Element {
	tk := theme.TokensOf()
	s := spacing()
	e := ui.Row().Style(style.Padding(s), style.Background(theme.Over(tk.Card, tk.Muted.Alpha(0.5))), style.BorderColor(tk.Border), style.BorderWidth(1, 0, 0, 0))
	e.Children(content)
	return e
}

// WithFooter adjusts a Card made by Card to sit flush above a Footer: no
// bottom padding. The card keeps its full corners and ring; Clip cuts
// the Footer to them.
func WithFooter(e ui.Element) ui.Element {
	return e.Style(style.Padding(spacing(), 0, 0, 0))
}

// FooterCorners rounds a Footer's bottom corners just inside the card's
// ring, so the card's own ring stays unbroken around them.
func FooterCorners(e ui.Element) ui.Element {
	tk := theme.TokensOf()
	r := tk.Radius + 3
	return e.Style(style.Radius(0, 0, r, r))
}

// SpacingOf reports the spacing Card would use for p, for callers that
// style the card element themselves (e.g. dropping the top padding under
// a flush image).
func SpacingOf(p Props) float32 { return spacingOf(p) }
