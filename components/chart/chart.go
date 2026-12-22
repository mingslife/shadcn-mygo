// Package chart is the shadcn/ui Chart for MyGo: bar, area and donut plots
// drawn with the theme's chart palette, with the grid and axis labels of
// the docs' demos. Plots read their data each frame; hovering a bar band
// washes it, as Recharts' cursor does.
package chart

import (
	"math"
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Series is one named run of values, one per label.
type Series struct {
	Label  string
	Color  ui.Color
	Values []float64
}

// Slice is one share of a donut.
type Slice struct {
	Label string
	Value float64
	Color ui.Color
}

// Props configures the plot, the chart parts brought in one at a time as
// the docs' Recharts composition: grid, axis, tooltip.
type Props struct {
	// Height sizes the plot area; 0 uses 200 tall.
	Height float32
	// Grid draws the thin horizontal grid lines, as CartesianGrid
	// vertical={false}; off by default, as a bare BarChart.
	Grid bool
	// Axis draws the category labels under the bands, as XAxis.
	Axis bool
	// Tooltip shows the hovered band's values in a floating card, as
	// ChartTooltip; the band wash draws with it.
	Tooltip bool
	// Square leaves the bar tops square, as a Bar without radius.
	Square bool
	// Tick formats each axis label, as XAxis tickFormatter; returning ""
	// hides that tick, as minTickGap does.
	Tick func(string) string
}

func plotHeight(p Props) float32 {
	if p.Height > 0 {
		return p.Height
	}
	return 200
}

// domainTop leaves a little headroom over the data's peak, as Recharts'
// auto domain: the tallest bar reaches ~95% of the plot.
func domainTop(series []Series) float64 {
	peak := 0.0
	for _, s := range series {
		for _, v := range s.Values {
			peak = math.Max(peak, v)
		}
	}
	if peak <= 0 {
		return 1
	}
	return peak / 0.95
}

// gridLines draws the thin solid grid lines across the plot.
func gridLines(pt *ui.Painter, r ui.Rect, tk *theme.Tokens) {
	var path ui.Path
	for i := 0; i <= 4; i++ {
		y := r.Y + r.H*float32(i)/4
		path.MoveTo(r.X, y).LineTo(r.X+r.W, y)
	}
	pt.StrokePath(&path, 1, tk.Border.Alpha(0.6))
}

func tick(v float64) string {
	if v == math.Trunc(v) {
		return strconv.Itoa(int(v))
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// xLabels draws the labels under the plot, one per band.
func xLabels(c *ui.Context, labels []string, p Props, tk *theme.Tokens) {
	row := ui.Row(c).FillWidth().PaddingTop(8)
	row.Children(func() {
		for _, l := range labels {
			if p.Tick != nil {
				l = p.Tick(l)
			}
			l := l
			cell := ui.Column(c).Grow(1).Center()
			cell.Children(func() {
				if l != "" {
					// A zero-width centered row lets a tick wider than its
					// band overflow evenly, as Recharts' spaced ticks,
					// instead of ellipsizing to the cell.
					ui.Row(c).Width(0).Justify(ui.Center).Children(func() {
						ui.Text(c, l).SingleLine().Shrink(0).FontSize(12).TextColor(tk.MutedForeground)
					})
				}
			})
		}
	})
}

// barGroup lays one band's bars with Recharts' defaults: the group takes
// 90% of the band (barCategoryGap "10%") and bars sit 4px apart (barGap).
// barW is pixel-rounded so every bar in the plot draws the same width.
func barGroup(bandW float32, n int) (groupW, barW, gap float32) {
	groupW = bandW * 0.9
	if n == 1 {
		barW = float32(math.Round(float64(groupW)))
		return groupW, barW, 0
	}
	gap = min(4, bandW*0.1)
	barW = float32(math.Round(float64((groupW - gap*float32(n-1)) / float32(n))))
	groupW = barW*float32(n) + gap*float32(n-1)
	return
}

// Bar draws grouped vertical bars: one band per label, one bar per series.
func Bar(c *ui.Context, labels []string, series []Series, p Props) ui.Element {
	tk := theme.TokensOf(c)
	h := plotHeight(p)
	top := domainTop(series)
	e := ui.Column(c).Gap(0).FillWidth()
	e.Children(func() {
		row := ui.Row(c).Gap(0).FillWidth()
		row.Children(func() {
			plot := ui.Box(c).Height(h).Grow(1).MinWidth(0)
			hover, hoverY := -1, float32(0)
			if p.Tooltip && plot.Hovered() {
				x, y, _ := plot.PointerPosition()
				b := plot.Bounds()
				if b.W > 0 {
					band := int(x / (b.W / float32(len(labels))))
					if band >= 0 && band < len(labels) {
						hover, hoverY = band, y
					}
				}
			}
			plot.Draw(func(pt *ui.Painter, r ui.Rect) {
				if p.Grid {
					gridLines(pt, r, tk)
				}
				bandW := r.W / float32(len(labels))
				if hover >= 0 {
					pt.Fill(ui.Rect{X: r.X + float32(hover)*bandW, Y: r.Y, W: bandW, H: r.H},
						tk.Muted.Alpha(0.5), 0)
				}
				groupW, barW, gap := barGroup(bandW, len(series))
				radii := [4]float32{4, 4, 0, 0}
				if p.Square {
					radii = [4]float32{}
				}
				for i := range labels {
					x0 := r.X + float32(i)*bandW + (bandW-groupW)/2
					for j, s := range series {
						if i >= len(s.Values) {
							continue
						}
						vh := r.H * float32(s.Values[i]/top)
						// Snap the left edge so fractional bands don't
						// antialias bars into uneven widths.
						x := float32(math.Round(float64(x0 + float32(j)*(barW+gap))))
						pt.FillRadii(ui.Rect{X: x, Y: r.Y + r.H - vh, W: barW, H: vh},
							radii, s.Color)
					}
				}
			})
			if hover >= 0 {
				// The card floats in an Overlay, above everything in the
				// window — axis labels and legends can't cover it.
				b, label, y := plot.Bounds(), labels[hover], hoverY
				ui.Overlay(c, func() {
					tooltip(c, tk, label, series, hover, y, b, len(labels))
				})
			}
		})
		if p.Axis {
			xLabels(c, labels, p, tk)
		}
	})
	return e
}

// tooltip floats the hovered band's card by the pointer, as
// ChartTooltipContent: the label, then a dot, name and value per series.
// b is the plot's window rect; the card places against it in the Overlay.
func tooltip(c *ui.Context, tk *theme.Tokens, label string, series []Series, i int, y float32, b ui.Rect, n int) {
	bandW := b.W / float32(max(1, n))
	const cardW = 150
	left := float32(i+1)*bandW + 8
	if left+cardW > b.W {
		left = float32(i)*bandW - cardW - 8
	}
	left = b.X + max(0, left)
	top := b.Y + max(8, y-20)
	card := ui.Column(c).Absolute().Left(left).Top(top).Width(cardW).
		Gap(6).Padding(10, 12).
		Radius(tk.Radius).Background(tk.Background).
		Border(1, tk.Border).Shadow(0, 4, 6, -1, ui.RGBA(0, 0, 0, 0.1)).
		IgnoreInput(true)
	card.Children(func() {
		ui.Text(c, label).SingleLine().FontSize(13).FontWeight(500).TextColor(tk.Foreground)
		for _, s := range series {
			s := s
			if i >= len(s.Values) {
				continue
			}
			ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
				ui.Box(c).Size(8, 8).Radius(2).Background(s.Color)
				ui.Text(c, s.Label).SingleLine().FontSize(12).TextColor(tk.MutedForeground)
				ui.Row(c).Grow(1).Justify(ui.End).Children(func() {
					ui.Text(c, tick(s.Values[i])).SingleLine().FontSize(12).
						FontWeight(600).TextColor(tk.Foreground)
				})
			})
		}
	})
}

// Area draws each series as a line over a gradient fill to the axis.
func Area(c *ui.Context, labels []string, series []Series, p Props) ui.Element {
	tk := theme.TokensOf(c)
	h := plotHeight(p)
	top := domainTop(series)
	e := ui.Column(c).Gap(0).FillWidth()
	e.Children(func() {
		row := ui.Row(c).Gap(0).FillWidth()
		row.Children(func() {
			plot := ui.Box(c).Height(h).Grow(1).MinWidth(0)
			plot.Draw(func(pt *ui.Painter, r ui.Rect) {
				if p.Grid {
					gridLines(pt, r, tk)
				}
				bandW := r.W / float32(len(labels))
				for _, s := range series {
					var line, fill ui.Path
					for i, v := range s.Values {
						if i >= len(labels) {
							break
						}
						x := r.X + (float32(i)+0.5)*bandW
						y := r.Y + r.H - r.H*float32(v/top)
						if i == 0 {
							line.MoveTo(x, y)
							fill.MoveTo(x, r.Y+r.H).LineTo(x, y)
						} else {
							line.LineTo(x, y)
							fill.LineTo(x, y)
						}
						if i == len(s.Values)-1 || i == len(labels)-1 {
							fill.LineTo(x, r.Y+r.H).Close()
						}
					}
					pt.FillPathGradient(&fill, ui.LinearGradient{
						From: s.Color.Alpha(0.4), To: s.Color.Alpha(0.05), Angle: 180,
					})
					line.Cap(ui.RoundCap).Join(ui.RoundJoin)
					pt.StrokePath(&line, 2, s.Color)
				}
			})
		})
		if p.Axis {
			xLabels(c, labels, p, tk)
		}
	})
	return e
}

// Donut draws the shares as a ring 200 wide, with centerTitle and centerSub
// in its hole.
func Donut(c *ui.Context, slices []Slice, centerTitle, centerSub string) ui.Element {
	tk := theme.TokensOf(c)
	total := 0.0
	for _, s := range slices {
		total += s.Value
	}
	e := ui.Box(c).Size(200, 200).Shrink(0)
	e.Draw(func(pt *ui.Painter, r ui.Rect) {
		var stops []ui.GradientStop
		at := float32(0)
		for _, s := range slices {
			next := at + float32(s.Value/total)
			stops = append(stops, ui.GradientStop{Color: s.Color, At: at},
				ui.GradientStop{Color: s.Color, At: next})
			at = next
		}
		pt.FillConicGradient(r, ui.ConicGradient{Stops: stops}, 999)
		inner := ui.Rect{X: r.X + 40, Y: r.Y + 40, W: r.W - 80, H: r.H - 80}
		pt.Fill(inner, tk.Background, 999)
	})
	e.Children(func() {
		col := ui.Column(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).
			Center().Gap(0).IgnoreInput(true)
		col.Children(func() {
			ui.Text(c, centerTitle).SingleLine().FontSize(24).FontWeight(700).
				TextColor(tk.Foreground)
			ui.Text(c, centerSub).SingleLine().FontSize(12).
				TextColor(tk.MutedForeground)
		})
	})
	return e
}

// Legend draws the series' dots and names on a centered row.
func Legend(c *ui.Context, series []Series) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.Row(c).Center().Gap(16).PaddingTop(8)
	e.Children(func() {
		for _, s := range series {
			s := s
			ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
				ui.Box(c).Size(8, 8).Radius(2).Background(s.Color)
				ui.Text(c, s.Label).SingleLine().FontSize(12).TextColor(tk.Foreground)
			})
		}
	})
	return e
}
