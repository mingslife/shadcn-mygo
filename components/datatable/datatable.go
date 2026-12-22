// Package datatable is the shadcn/ui Data Table pieces for MyGo: the
// sortable column header over the Table's own cells. The table itself —
// filtering, selection, pagination — composes the Input, Checkbox, Select,
// Button and Pagination components, as the docs' payments demo shows.
package datatable

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Sort is the table's ordering: the column key and its direction. The zero
// Sort keeps the rows as they come.
type Sort struct {
	Key  string
	Desc bool
}

// SortHeader draws a header cell button cycling its column through
// ascending, descending and unsorted, writing the signal's Sort. The cell
// grows as the Table's HeaderCell does.
func SortHeader(label, key string, sort *ui.Signal[Sort]) ui.Element {
	tk := theme.TokensOf()
	cell := ui.Row().Style(style.Align(style.Center), style.Height(40), style.Padding(0, 8, 0, 8), style.NoShrink(true), style.Grow(1))
	cell.Children(func() {
		e := ui.Row().Style(
			style.Align(style.Center), style.Gap(4), style.Height(32), style.Padding(0, 8, 0, 8),
			style.Radius(tk.Radius-4), style.Cursor(style.CursorPointer), style.NoShrink(true),
			style.Hover(style.Background(tk.Muted)),
		).FocusRing(false)
		e.Children(func() {
			ui.Text(label).Style(style.SingleLine(true), style.FontSize(14), style.FontWeight(500), style.TextColor(tk.Foreground))
			ui.Icon(func() *ui.SVG {
				s := sort.Get()
				if s.Key == key {
					if s.Desc {
						return arrowDown
					}
					return arrowUp
				}
				return upDown
			}).Style(style.FontSize(14), style.TextColor(tk.MutedForeground))
		})
		e.OnClick(func() {
			sort.Update(func(s Sort) Sort {
				switch {
				case s.Key != key:
					return Sort{Key: key}
				case !s.Desc:
					return Sort{Key: key, Desc: true}
				default:
					return Sort{}
				}
			})
		})
	})
	return cell
}

var (
	upDown    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m7 15 5 5 5-5"/><path d="m7 9 5-5 5 5"/></svg>`))
	arrowUp   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m5 12 7-7 7 7"/><path d="M12 19V5"/></svg>`))
	arrowDown = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 5v14"/><path d="m19 12-7 7-7-7"/></svg>`))
)
