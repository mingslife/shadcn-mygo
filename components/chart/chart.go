// Package chart is the shadcn/ui Chart for MyGo: bar, area and donut plots
// drawn with the theme's chart palette, with the grid and axis labels of
// the docs' demos. Hovering a bar band washes it, as Recharts' cursor does.
package chart

import (
	"math"
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Series is one named run of values, one per label.
type Series struct {
	Label  string
	Color  style.Color
	Values []float64
}

// Slice is one share of a donut.
type Slice struct {
	Label string
	Value float64
	Color style.Color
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
func xLabels(labels []string, p Props) {
	muted := theme.Adaptive(func(t *theme.Tokens) style.Color { return t.MutedForeground })
	row := ui.Row().Style(style.Width(style.Fill), style.Padding(8, 0, 0, 0))
	row.Children(func() {
		for _, l := range labels {
			if p.Tick != nil {
				l = p.Tick(l)
			}
			l := l
			cell := ui.Column().Style(style.Grow(1), style.Align(style.Center), style.Justify(style.Center))
			cell.Children(func() {
				if l != "" {
					ui.Row().Style(style.Width(0), style.Justify(style.Center)).Children(func() {
						ui.Text(l).Style(style.SingleLine(true), style.NoShrink(true), style.FontSize(12), style.TextColor(muted))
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
func Bar(labels []string, series []Series, p Props) ui.Element {
	h := plotHeight(p)
	top := domainTop(series)
	hover := ui.NewSignal(-1)
	hoverY := ui.NewSignal(float32(0))

	e := ui.Column().Style(style.Gap(0), style.Width(style.Fill))
	e.Children(func() {
		row := ui.Row().Style(style.Gap(0), style.Width(style.Fill))
		row.Children(func() {
			plot := ui.Box().Style(style.Height(h), style.Grow(1), style.MinWidth(0))
			ui.Effect(func() {
				_ = hover.Get()
				plot.Repaint()
			})
			if p.Tooltip && len(labels) > 0 {
				plot.OnPointerMove(func(x, y float32) {
					b := plot.Bounds()
					if b.W <= 0 {
						return
					}
					band := int(x / (b.W / float32(len(labels))))
					if band >= 0 && band < len(labels) {
						hover.Set(band)
						hoverY.Set(y)
					} else {
						hover.Set(-1)
					}
				})
				plot.OnHover(func(in bool) {
					if !in {
						hover.Set(-1)
					}
				})
			}
			plot.Draw(func(pt *ui.Painter, r ui.Rect) {
				tk := theme.TokensOf()
				if p.Grid {
					gridLines(pt, r, tk)
				}
				if len(labels) == 0 {
					return
				}
				bandW := r.W / float32(len(labels))
				if hi := hover.Peek(); hi >= 0 {
					pt.Fill(ui.Rect{X: r.X + float32(hi)*bandW, Y: r.Y, W: bandW, H: r.H},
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
						x := float32(math.Round(float64(x0 + float32(j)*(barW+gap))))
						pt.FillRadii(ui.Rect{X: x, Y: r.Y + r.H - vh, W: barW, H: vh},
							radii, s.Color)
					}
				}
			})
			if p.Tooltip && len(labels) > 0 {
				ui.Show(func() bool { return hover.Get() >= 0 }, func() {
					ui.Overlay(func() {
						ui.Dynamic(func() {
							hi := hover.Get()
							if hi < 0 || hi >= len(labels) {
								return
							}
							tooltip(labels[hi], series, hi, hoverY.Get(), plot.Bounds(), len(labels))
						})
					})
				})
			}
		})
		if p.Axis {
			xLabels(labels, p)
		}
	})
	return e
}

// tooltip floats the hovered band's card by the pointer, as
// ChartTooltipContent: the label, then a dot, name and value per series.
// b is the plot's window rect; the card places against it in the Overlay.
func tooltip(label string, series []Series, i int, y float32, b ui.Rect, n int) {
	tk := theme.TokensOf()
	bandW := b.W / float32(max(1, n))
	const cardW = 150
	left := float32(i+1)*bandW + 8
	if left+cardW > b.W {
		left = float32(i)*bandW - cardW - 8
	}
	left = b.X + max(0, left)
	top := b.Y + max(8, y-20)
	fg := theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground })
	muted := theme.Adaptive(func(t *theme.Tokens) style.Color { return t.MutedForeground })
	card := ui.Column().Style(
		style.Position(style.Absolute), style.Left(left), style.Top(top),
		style.Width(cardW), style.Gap(6), style.Padding(10, 12), style.Radius(tk.Radius),
		style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Background })),
		style.BorderWidth(1),
		style.BorderColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Border })),
		style.Shadow(style.BoxShadow{X: 0, Y: 4, Blur: 6, Spread: -1, Color: style.RGBA(0, 0, 0, 0.1)}),
	).IgnoreInput(true)
	card.Children(func() {
		ui.Text(label).Style(style.SingleLine(true), style.FontSize(13), style.FontWeight(500), style.TextColor(fg))
		for _, s := range series {
			s := s
			if i >= len(s.Values) {
				continue
			}
			ui.Row().Style(style.Align(style.Center), style.Gap(6)).Children(func() {
				ui.Box().Style(style.Width(8), style.Height(8), style.Radius(2), style.Background(s.Color))
				ui.Text(s.Label).Style(style.SingleLine(true), style.FontSize(12), style.TextColor(muted))
				ui.Row().Style(style.Grow(1), style.Justify(style.End)).Children(func() {
					ui.Text(tick(s.Values[i])).Style(style.SingleLine(true), style.FontSize(12), style.FontWeight(600), style.TextColor(fg))
				})
			})
		}
	})
}

// Area draws each series as a line over a gradient fill to the axis.
func Area(labels []string, series []Series, p Props) ui.Element {
	h := plotHeight(p)
	top := domainTop(series)
	e := ui.Column().Style(style.Gap(0), style.Width(style.Fill))
	e.Children(func() {
		row := ui.Row().Style(style.Gap(0), style.Width(style.Fill))
		row.Children(func() {
			plot := ui.Box().Style(style.Height(h), style.Grow(1), style.MinWidth(0))
			plot.Draw(func(pt *ui.Painter, r ui.Rect) {
				tk := theme.TokensOf()
				if p.Grid {
					gridLines(pt, r, tk)
				}
				if len(labels) == 0 {
					return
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
			xLabels(labels, p)
		}
	})
	return e
}

// Donut draws the shares as a ring 200 wide, with centerTitle and centerSub
// in its hole.
func Donut(slices []Slice, centerTitle, centerSub string) ui.Element {
	total := 0.0
	for _, s := range slices {
		total += s.Value
	}
	e := ui.Box().Style(style.Width(200), style.Height(200), style.NoShrink(true))
	e.Draw(func(pt *ui.Painter, r ui.Rect) {
		tk := theme.TokensOf()
		if total > 0 {
			var stops []ui.GradientStop
			at := float32(0)
			for _, s := range slices {
				next := at + float32(s.Value/total)
				stops = append(stops, ui.GradientStop{Color: s.Color, At: at},
					ui.GradientStop{Color: s.Color, At: next})
				at = next
			}
			pt.FillConicGradient(r, ui.ConicGradient{Stops: stops}, 999)
		}
		inner := ui.Rect{X: r.X + 40, Y: r.Y + 40, W: r.W - 80, H: r.H - 80}
		pt.Fill(inner, tk.Background, 999)
	})
	e.Children(func() {
		col := ui.Column().Style(style.Position(style.Absolute), style.Left(0), style.Top(0), style.Right(0), style.Bottom(0), style.Align(style.Center), style.Justify(style.Center), style.Gap(0)).IgnoreInput(true)
		col.Children(func() {
			ui.Text(centerTitle).Style(
				style.SingleLine(true), style.FontSize(24), style.FontWeight(700),
				style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground })),
			)
			ui.Text(centerSub).Style(
				style.SingleLine(true), style.FontSize(12),
				style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.MutedForeground })),
			)
		})
	})
	return e
}

// Legend draws the series' dots and names on a centered row.
func Legend(series []Series) ui.Element {
	fg := theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground })
	e := ui.Row().Style(style.Align(style.Center), style.Justify(style.Center), style.Gap(16), style.Padding(8, 0, 0, 0))
	e.Children(func() {
		for _, s := range series {
			s := s
			ui.Row().Style(style.Align(style.Center), style.Gap(6)).Children(func() {
				ui.Box().Style(style.Width(8), style.Height(8), style.Radius(2), style.Background(s.Color))
				ui.Text(s.Label).Style(style.SingleLine(true), style.FontSize(12), style.TextColor(fg))
			})
		}
	})
	return e
}
