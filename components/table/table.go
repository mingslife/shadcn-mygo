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

// Header opens the header rows; their cells are HeaderCell.
func Header(c *ui.Context, content func()) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.Column(c).Shrink(0).BorderWidth(0, 0, 1, 0).BorderColor(tk.Border)
	e.Children(content)
	return e
}

// Body opens the body rows; the last has no rule below it.
func Body(c *ui.Context, content func()) ui.Element {
	e := ui.Column(c).Shrink(0)
	e.Children(content)
	return e
}

// Footer opens a muted row of totals, with a rule above and the medium weight.
func Footer(c *ui.Context, content func()) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.Row(c).AlignItems(ui.Center).Grow(1).Shrink(0).
		Background(theme.Over(tk.Background, tk.Muted.Alpha(0.5))).
		BorderWidth(1, 0, 0, 0).BorderColor(tk.Border)
	e.Children(content)
	return e
}

// Row draws a row; cells and header cells go inside it. Selected fills it with
// the muted color, and SelectedRow draws a row that a click selects.
func Row(c *ui.Context, content func()) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.Row(c).AlignItems(ui.Center).FillWidth().Shrink(0).
		BorderWidth(0, 0, 1, 0).BorderColor(tk.Border)
	e.Children(content)
	return e
}

// SelectedRow is Row filled with the muted color, as a chosen row.
func SelectedRow(c *ui.Context, selected bool, content func()) ui.Element {
	tk := theme.TokensOf(c)
	e := Row(c, content)
	if selected {
		e.Background(tk.Muted)
	}
	return e
}

// HeaderCell draws a header cell: left-aligned, medium weight, 40 tall.
func HeaderCell(c *ui.Context, label string) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.Row(c).AlignItems(ui.Center).Height(40).PaddingX(8).Shrink(0).Grow(1)
	e.Children(func() {
		ui.Text(c, label).SingleLine().FontSize(14).FontWeight(500).
			TextColor(tk.Foreground)
	})
	return e
}

// Cell draws a body cell, 8 of padding all round.
func Cell(c *ui.Context, label string) ui.Element {
	return CellElement(c, func() {
		ui.Text(c, label).SingleLine().FontSize(14).TextColor(theme.TokensOf(c).Foreground)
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
