// Package table is the shadcn/ui Table for MyGo: a data table with a header
// row, body rows divided by hairlines, and an optional muted footer.
package table

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Props configures the table.
type Props struct {
	// Width sets the table's width; 0 fills the parent.
	Width float32
}

// Table draws the table; build Header, Body and Footer inside content. It
// fills the room it is given, its columns sharing it, as shadcn's table does;
// a cell too narrow for its text ends it with "…".
func Table(c *ui.Context, p Props, content func()) ui.Element {
	// A plain column, not a scroll viewport: a viewport sizes to its content,
	// and the columns would then share that rather than the room given.
	e := ui.Column(c).Shrink(0).Grow(1).FillWidth().FontSize(14)
	if p.Width > 0 {
		e.Width(p.Width)
	}
	e.Children(content)
	return e
}

// Header opens the header rows; their cells are HeaderCell. The rows draw
// their own rule below, as the docs' [&_tr]:border-b.
func Header(c *ui.Context, content func()) ui.Element {
	e := ui.Column(c).Shrink(0)
	e.Children(content)
	return e
}

// Body opens the body rows; the last has no rule below it.
func Body(c *ui.Context, content func()) ui.Element {
	e := ui.Column(c).Shrink(0)
	e.Children(content)
	return e
}

// Footer opens a muted row of totals with the medium weight. The last body
// row's rule separates it — no border of its own, which would double the line.
func Footer(c *ui.Context, content func()) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.Row(c).AlignItems(ui.Center).Grow(1).Shrink(0).
		Background(theme.Over(tk.Background, tk.Muted.Alpha(0.5)))
	e.Children(content)
	return e
}

// Row draws a row; cells and header cells go inside it. A hover washes it
// muted/50, as the docs' hover:bg-muted/50; SelectedRow fills a chosen row
// with the muted color.
func Row(c *ui.Context, content func()) ui.Element {
	return SelectedRow(c, false, content)
}

// SelectedRow is Row filled with the muted color when selected, as
// data-state=selected; unselected rows wash on hover.
func SelectedRow(c *ui.Context, selected bool, content func()) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.Row(c).AlignItems(ui.Center).FillWidth().Shrink(0).
		BorderWidth(0, 0, 1, 0).BorderColor(tk.Border)
	if selected {
		e.Background(tk.Muted)
	} else if e.Hovered() {
		e.Background(theme.Over(tk.Background, tk.Muted.Alpha(0.5)))
	}
	e.Children(content)
	return e
}

// HeaderCell draws a header cell: left-aligned, medium weight, 40 tall.
func HeaderCell(c *ui.Context, label string) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.Row(c).AlignItems(ui.Center).Height(40).PaddingX(8).Shrink(0).Grow(1)
	e.Children(func() {
		ui.Text(c, label).SingleLine().FontSize(14).FontWeight(500).
			FixedLineHeight(20).TextColor(tk.Foreground)
	})
	return e
}

// Cell draws a body cell, 8 of padding all round over a 20px line, so the
// row stands 37 tall with its rule, as the docs' table.
func Cell(c *ui.Context, label string) ui.Element {
	return CellElement(c, func() {
		ui.Text(c, label).SingleLine().FontSize(14).FixedLineHeight(20).
			TextColor(theme.TokensOf(c).Foreground)
	})
}

// CellElement draws a body cell holding content, for a badge or a checkbox
// rather than text.
func CellElement(c *ui.Context, content func()) ui.Element {
	e := ui.Column(c).Justify(ui.Center).Padding(8).Shrink(0).Grow(1)
	e.Children(content)
	return e
}

// Caption draws the table's caption below it, in the muted color.
func Caption(c *ui.Context, text string) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.Row(c).Padding(8).FillWidth()
	e.Children(func() {
		ui.Text(c, text).SingleLine().FontSize(14).TextColor(tk.MutedForeground)
	})
	return e
}
