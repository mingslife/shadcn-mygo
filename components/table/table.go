// Package table is the shadcn/ui Table for MyGo: a data table with a header
// row, body rows divided by hairlines, and an optional muted footer.
package table

import (
	s "github.com/egoist/mygo/style"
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
func Table(p Props, content func()) ui.Element {
	// A plain column, not a scroll viewport: a viewport sizes to its content,
	// and the columns would then share that rather than the room given.
	attrs := []s.Attr{s.NoShrink(true), s.Grow(1), s.Width(s.Fill), s.FontSize(14)}
	if p.Width > 0 {
		attrs = append(attrs, s.Width(p.Width))
	}
	e := ui.Column().Style(attrs...)
	e.Children(content)
	return e
}

// Header opens the header rows; their cells are HeaderCell. The rows draw
// their own rule below, as the docs' [&_tr]:border-b.
func Header(content func()) ui.Element {
	e := ui.Column().Style(s.NoShrink(true))
	e.Children(content)
	return e
}

// Body opens the body rows; the last has no rule below it.
func Body(content func()) ui.Element {
	e := ui.Column().Style(s.NoShrink(true))
	e.Children(content)
	return e
}

// Footer opens a muted row of totals with the medium weight. The last body
// row's rule separates it — no border of its own, which would double the line.
func Footer(content func()) ui.Element {
	tk := theme.TokensOf()
	e := ui.Row().Style(
		s.Align(s.Center), s.Grow(1), s.NoShrink(true),
		s.Background(theme.Over(tk.Background, tk.Muted.Alpha(0.5))),
	)
	e.Children(content)
	return e
}

// Row draws a row; cells and header cells go inside it. A hover washes it
// muted/50, as the docs' hover:bg-muted/50; SelectedRow fills a chosen row
// with the muted color.
func Row(content func()) ui.Element {
	return SelectedRow(false, content)
}

// SelectedRow is Row filled with the muted color while selected is true, as
// data-state=selected; rows wash on hover. selected may be a bool, a
// function, signal or memo giving one, which it follows.
func SelectedRow[V ui.BoolValue](selected V, content func()) ui.Element {
	tk := theme.TokensOf()
	isSelected := boolFn(selected)
	attrs := []s.Attr{
		s.Align(s.Center), s.Width(s.Fill), s.NoShrink(true),
		s.BorderColor(tk.Border), s.BorderWidth(0, 0, 1, 0),
		s.Background(func() s.Color {
			if isSelected() {
				return tk.Muted
			}
			return s.Transparent
		}),
		s.Hover(s.Background(theme.Over(tk.Background, tk.Muted.Alpha(0.5)))),
	}
	e := ui.Row().Style(attrs...)
	e.Children(content)
	return e
}

// boolFn reads a BoolValue, a bool or a function of one.
func boolFn[V ui.BoolValue](v V) func() bool {
	switch x := any(v).(type) {
	case bool:
		return func() bool { return x }
	case func() bool:
		return x
	case interface{ Get() bool }:
		return x.Get
	}
	return func() bool { return false }
}

// HeaderCell draws a header cell: left-aligned, medium weight, 40 tall.
func HeaderCell(label string) ui.Element {
	tk := theme.TokensOf()
	e := ui.Row().Style(s.Align(s.Center), s.Height(40), s.Padding(0, 8, 0, 8), s.NoShrink(true), s.Grow(1))
	e.Children(func() {
		ui.Text(label).Style(s.SingleLine(true), s.FontSize(14), s.FontWeight(500), s.FixedLineHeight(20), s.TextColor(tk.Foreground))
	})
	return e
}

// Cell draws a body cell, 8 of padding all round over a 20px line, so the
// row stands 37 tall with its rule, as the docs' table.
func Cell(label string) ui.Element {
	return CellElement(func() {
		ui.Text(label).Style(s.SingleLine(true), s.FontSize(14), s.FixedLineHeight(20), s.TextColor(theme.TokensOf().Foreground))
	})
}

// CellElement draws a body cell holding content, for a badge or a checkbox
// rather than text.
func CellElement(content func()) ui.Element {
	e := ui.Column().Style(s.Justify(s.Center), s.Padding(8), s.NoShrink(true), s.Grow(1))
	e.Children(content)
	return e
}

// Caption draws the table's caption below it, in the muted color.
func Caption(text string) ui.Element {
	tk := theme.TokensOf()
	e := ui.Row().Style(s.Padding(8), s.Width(s.Fill))
	e.Children(func() {
		ui.Text(text).Style(s.SingleLine(true), s.FontSize(14), s.TextColor(tk.MutedForeground))
	})
	return e
}
