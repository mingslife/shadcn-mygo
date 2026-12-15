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

// Props sizes the plot area; 0 uses 200 tall.
type Props struct {
	Height float32
}

// padL leaves room for the value labels at the left.
const padL = 36

func plotHeight(p Props) float32 {
	if p.Height > 0 {
		return p.Height
	}
	return 200
}

// niceMax rounds the data's peak up to a readable axis top.
func niceMax(series []Series) float64 {
	peak := 0.0
	for _, s := range series {
		for _, v := range s.Values {
			peak = math.Max(peak, v)
		}
	}
	if peak <= 0 {
		return 1
	}
	step := math.Pow(10, math.Floor(math.Log10(peak)))
	for _, m := range []float64{1, 2, 2.5, 5, 10} {
		if peak <= step*m {
			return step * m
		}
	}
	return step * 10
}

// axis draws the dashed grid lines across the plot.
func axis(pt *ui.Painter, r ui.Rect, tk *theme.Tokens) {
	var path ui.Path
	for i := 0; i <= 4; i++ {
		y := r.Y + r.H*float32(i)/4
		path.MoveTo(r.X+padL, y).LineTo(r.X+r.W, y)
	}
	path.Dash(0, 3, 3)
	pt.StrokePath(&path, 1, tk.Border)
}

// labelColumn draws the y-axis value labels on the grid lines' heights.
func labelColumn(c *ui.Context, h float32, top float64, tk *theme.Tokens) {
	box := ui.Box(c).Width(padL - 6).Height(h).Shrink(0)
	box.Children(func() {
		for i := 0; i <= 4; i++ {
			v := top * float64(4-i) / 4
			y := h*float32(i)/4 - 7
			if y < 0 {
				y = 0
			}
			if y > h-14 {
				y = h - 14
			}
			ui.Text(c, tick(v)).SingleLine().FontSize(11).
				TextColor(tk.MutedForeground).
				Absolute().Right(0).Top(y)
		}
	})
}

func tick(v float64) string {
	if v == math.Trunc(v) {
		return strconv.Itoa(int(v))
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// xLabels draws the labels under the plot, one per band.
func xLabels(c *ui.Context, labels []string, tk *theme.Tokens) {
	row := ui.Row(c).FillWidth().PaddingTop(6)
	row.Children(func() {
		for _, l := range labels {
			cell := ui.Column(c).Grow(1).Center()
			cell.Children(func() {
				ui.Text(c, l).SingleLine().FontSize(11).TextColor(tk.MutedForeground)
			})
		}
	})
}

// Bar draws grouped vertical bars: one band per label, one bar per series.
func Bar(c *ui.Context, labels []string, series []Series, p Props) ui.Element {
	tk := theme.TokensOf(c)
	h := plotHeight(p)
	top := niceMax(series)
	e := ui.Column(c).Gap(0).FillWidth()
	e.Children(func() {
		row := ui.Row(c).Gap(0).FillWidth()
		row.Children(func() {
			labelColumn(c, h, top, tk)
			plot := ui.Box(c).Height(h).Grow(1).MinWidth(0)
			hover := -1
			if plot.Hovered() {
				x, _, _ := plot.PointerPosition()
				b := plot.Bounds()
				if b.W > padL {
					band := int(x / ((b.W - padL) / float32(len(labels))))
					if band >= 0 && band < len(labels) {
						hover = band
					}
				}
			}
			plot.Draw(func(pt *ui.Painter, r ui.Rect) {
				axis(pt, r, tk)
				w := r.W - padL
				bandW := w / float32(len(labels))
				if hover >= 0 {
					pt.Fill(ui.Rect{X: r.X + padL + float32(hover)*bandW, Y: r.Y, W: bandW, H: r.H},
						tk.Muted.Alpha(0.5), 0)
				}
				barW := bandW * 0.6 / float32(len(series))
				for i := range labels {
					for j, s := range series {
						if i >= len(s.Values) {
							continue
						}
						vh := r.H * float32(s.Values[i]/top)
						x := r.X + padL + float32(i)*bandW + bandW*0.2 + float32(j)*barW
						pt.FillRadii(ui.Rect{X: x + 1, Y: r.Y + r.H - vh, W: barW - 2, H: vh},
							[4]float32{4, 4, 0, 0}, s.Color)
					}
				}
			})
		})
		ui.Row(c).FillWidth().Children(func() {
			ui.Box(c).Width(padL - 6).Shrink(0)
			ui.Column(c).Grow(1).MinWidth(0).Children(func() { xLabels(c, labels, tk) })
		})
	})
	return e
}

// Area draws each series as a line over a gradient fill to the axis.
func Area(c *ui.Context, labels []string, series []Series, p Props) ui.Element {
	tk := theme.TokensOf(c)
	h := plotHeight(p)
	top := niceMax(series)
	e := ui.Column(c).Gap(0).FillWidth()
	e.Children(func() {
		row := ui.Row(c).Gap(0).FillWidth()
		row.Children(func() {
			labelColumn(c, h, top, tk)
			plot := ui.Box(c).Height(h).Grow(1).MinWidth(0)
			plot.Draw(func(pt *ui.Painter, r ui.Rect) {
				axis(pt, r, tk)
				w := r.W - padL
				bandW := w / float32(len(labels))
				for _, s := range series {
					var line, fill ui.Path
					for i, v := range s.Values {
						if i >= len(labels) {
							break
						}
						x := r.X + padL + (float32(i)+0.5)*bandW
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
		ui.Row(c).FillWidth().Children(func() {
			ui.Box(c).Width(padL - 6).Shrink(0)
			ui.Column(c).Grow(1).MinWidth(0).Children(func() { xLabels(c, labels, tk) })
		})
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
