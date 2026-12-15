// Package datatable is the shadcn/ui Data Table pieces for MyGo: the
// sortable column header over the Table's own cells. The table itself —
// filtering, selection, pagination — composes the Input, Checkbox, Select,
// Button and Pagination components, as the docs' payments demo shows.
package datatable

import (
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
// ascending, descending and unsorted, writing *s. The cell grows as the
// Table's HeaderCell does.
func SortHeader(c *ui.Context, label, key string, s *Sort) ui.Element {
	tk := theme.TokensOf(c)
	cell := ui.Row(c).AlignItems(ui.Center).Height(40).PaddingX(8).Shrink(0).Grow(1)
	cell.Children(func() {
		e := ui.Row(c).AlignItems(ui.Center).Gap(4).Height(32).PaddingX(8).
			Radius(tk.Radius - 4).Cursor(ui.CursorPointer).FocusRing(false).Shrink(0)
		if e.Hovered() {
			e.Background(tk.Muted)
		}
		icon := upDown
		if s.Key == key {
			icon = arrowUp
			if s.Desc {
				icon = arrowDown
			}
		}
		e.Children(func() {
			ui.Text(c, label).SingleLine().FontSize(14).FontWeight(500).
				TextColor(tk.Foreground)
			ui.Icon(c, icon).FontSize(14).TextColor(tk.MutedForeground)
		})
		if e.Clicked() {
			switch {
			case s.Key != key:
				*s = Sort{Key: key}
			case !s.Desc:
				s.Desc = true
			default:
				*s = Sort{}
			}
			// The icon above drew with the old sort; ask for the turn.
			c.Invalidate()
		}
	})
	return cell
}

var (
	upDown    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m7 15 5 5 5-5"/><path d="m7 9 5-5 5 5"/></svg>`))
	arrowUp   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m5 12 7-7 7 7"/><path d="M12 19V5"/></svg>`))
	arrowDown = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 5v14"/><path d="m19 12-7 7-7-7"/></svg>`))
)
