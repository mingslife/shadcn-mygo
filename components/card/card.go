// Package card is the shadcn/ui Card for MyGo: a rounded surface with a 1px
// ring, holding a header (title + description), content and an optional
// muted footer. Compose the parts inside Card's content closure.
package card

import (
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
func Card(c *ui.Context, content func()) ui.Element {
	return With(c, Props{}, content)
}

// With is Card with Props: a smaller card or custom spacing.
func With(c *ui.Context, p Props, content func()) ui.Element {
	tk := theme.TokensOf(c)
	s := spacingOf(p)
	e := ui.Column(c).Gap(s).PaddingY(s).Radius(tk.Radius+4).Clip().
		Background(tk.Background).Border(1, tk.Foreground.Alpha(0.1)).
		TextColor(tk.Foreground).FontSize(14).Shrink(0)
	spacings = append(spacings, s)
	e.Children(content)
	spacings = spacings[:len(spacings)-1]
	return e
}

// Header draws the title and description block, padded to the card's edge.
// The description is regular weight muted text.
func Header(c *ui.Context, title, description string) ui.Element {
	return HeaderAction(c, title, description, nil)
}

// HeaderAction is Header with an action element factory (e.g. a Sign Up
// link button) placed at the title row's trailing edge, as CardAction.
func HeaderAction(c *ui.Context, title, description string, action func()) ui.Element {
	tk := theme.TokensOf(c)
	s := spacing()
	e := ui.Column(c).Gap(4).PaddingX(s)
	e.Children(func() {
		// Center across only: the title stays at the leading edge, as shadcn's
		// CardTitle, even when the row stretches to the card's width.
		row := ui.Row(c).AlignItems(ui.Center)
		row.Children(func() {
			if title != "" {
				ui.Text(c, title).FontSize(16).FontWeight(500).TextColor(tk.Foreground)
			}
			if action != nil {
				ui.Row(c).Grow(1).Justify(ui.End).Children(action)
			}
		})
		if description != "" {
			ui.Text(c, description).FontSize(14).FontWeight(400).TextColor(tk.MutedForeground)
		}
	})
	return e
}

// Content opens the padded content block.
func Content(c *ui.Context, content func()) ui.Element {
	e := ui.Column(c).PaddingX(spacing())
	e.Children(content)
	return e
}

// ContentEdge is Content without the horizontal inset: edge-to-edge content,
// as -mx-(--card-spacing) on CardContent.
func ContentEdge(c *ui.Context, content func()) ui.Element {
	e := ui.Column(c)
	e.Children(content)
	return e
}

// Footer draws a muted, top-bordered block flush with the card's bottom;
// the card drops its own bottom padding when a footer is last, so pass
// Footer as the final child and give Card PaddingY only on top via
// WithFooter.
func Footer(c *ui.Context, content func()) ui.Element {
	tk := theme.TokensOf(c)
	s := spacing()
	e := ui.Row(c).Padding(s).
		Background(theme.Over(tk.Background, tk.Muted.Alpha(0.5))).
		BorderWidth(1, 0, 0, 0).BorderColor(tk.Border)
	e.Children(content)
	return e
}

// WithFooter adjusts a Card made by Card to sit flush above a Footer: no
// bottom padding. The card keeps its full corners and border; Clip cuts
// the Footer to them.
func WithFooter(c *ui.Context, e ui.Element) ui.Element {
	return e.Padding(spacing(), 0, 0, 0)
}

// FooterCorners rounds a Footer's bottom corners just inside the card's
// border, so the card's own border ring stays unbroken around them.
func FooterCorners(c *ui.Context, e ui.Element) ui.Element {
	tk := theme.TokensOf(c)
	r := tk.Radius + 3
	return e.Radius(0, 0, r, r)
}

// SpacingOf reports the spacing Card would use for p, for callers that
// style the card element themselves (e.g. dropping the top padding under
// a flush image).
func SpacingOf(p Props) float32 { return spacingOf(p) }
