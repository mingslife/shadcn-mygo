// Package progress is the shadcn/ui Progress for MyGo: a rounded track
// filling toward a value between 0 and 100, with an optional label and value
// row above it.
package progress

import (
	"math"
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

var fill = ui.Animation{Duration: 300 * time.Millisecond, Ease: ui.CubicBezier(0.4, 0, 0.2, 1)}

// Props configures the label row drawn above the bar.
type Props struct {
	// Label captions the bar, as ProgressLabel; empty skips the row.
	Label string
	// ShowValue shows the percentage at the row's end, as ProgressValue.
	ShowValue bool
	// ValueText overrides the percentage text, e.g. Arabic-Indic numerals;
	// empty formats Value as "56%".
	ValueText string
}

// Progress draws the bar at value percent (0..100). Width comes from the
// caller (FillWidth or Width); the track is 4 DIPs tall, as h-1.
func Progress(c *ui.Context, value float64) ui.Element {
	tk := theme.TokensOf(c)
	v := float32(max(0, min(100, value)))
	track := ui.Box(c).Height(4).Radius(999).Background(tk.Muted).Shrink(0).
		Clip().Role(ui.RoleProgress).Range(0, 100, float64(v))
	track.Children(func() {
		bar := ui.Box(c).FillHeight().Background(tk.Primary)
		bar.WidthPercent(bar.AnimateTo("v", v, fill))
	})
	return track
}

// With draws the bar with a label row above it: the label at the start and,
// when ShowValue is set, the percentage at the end, as the docs'
// ProgressLabel and ProgressValue children.
func With(c *ui.Context, value float64, p Props) ui.Element {
	tk := theme.TokensOf(c)
	if p.Label == "" && !p.ShowValue {
		return Progress(c, value)
	}
	e := ui.Column(c).Gap(12).FillWidth()
	if p.Label != "" {
		e.Label(p.Label)
	}
	e.Children(func() {
		ui.Row(c).AlignItems(ui.Center).FillWidth().Children(func() {
			if p.Label != "" {
				ui.Text(c, p.Label).FontSize(14).FontWeight(500).TextColor(tk.Foreground)
			}
			if p.ShowValue {
				text := p.ValueText
				if text == "" {
					text = strconv.Itoa(int(math.Round(value))) + "%"
				}
				ui.Text(c, text).FontSize(14).TextColor(tk.MutedForeground).MarginStart(ui.Auto)
			}
		})
		bar := Progress(c, value)
		if p.Label != "" {
			bar.Label(p.Label)
		}
		bar.FillWidth()
	})
	return e
}
