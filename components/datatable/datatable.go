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

// SortHeader draws a header cell holding a ghost button that cycles its
// column through ascending, descending and unsorted, writing the signal's
// Sort. The cell grows as the Table's HeaderCell does; the button is the
// docs' ghost Button (h-8 px-2.5 gap-1.5 rounded-lg, ArrowUpDown glyph).
func SortHeader(label, key string, sort *ui.Signal[Sort]) ui.Element {
	tk := theme.TokensOf()
	cell := ui.Row().Style(style.Align(style.Center), style.Height(40), style.Padding(0, 8, 0, 8), style.NoShrink(true), style.Grow(1))
	cell.Children(func() {
		fg := theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground })
		hoverBg := theme.Adaptive(func(t *theme.Tokens) style.Color {
			if t.Dark {
				return t.Muted.Alpha(0.5)
			}
			return t.Muted
		})
		ring := theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Ring.Alpha(0.5) })
		e := ui.ButtonBase().Style(
			style.Gap(6), style.Height(32), style.Padding(0, 10, 0, 10),
			style.Radius(tk.Radius), style.FontSize(14), style.FontWeight(500),
			style.Cursor(style.CursorPointer), style.NoShrink(true),
			style.Hover(style.Background(hoverBg)),
			style.Pressed(style.Background(hoverBg), style.Translate(0, 1)),
			style.FocusVisible(style.Shadow(style.BoxShadow{Spread: 3, Color: ring})),
		).FocusRing(false)
		e.Children(func() {
			ui.Text(label).Style(style.SingleLine(true), style.FixedLineHeight(20), style.FontSize(14), style.FontWeight(500), style.TextColor(fg))
			ui.Icon(func() *ui.SVG {
				s := sort.Get()
				if s.Key == key {
					if s.Desc {
						return arrowDown
					}
					return arrowUp
				}
				return upDown
			}).Style(style.FontSize(16), style.NoShrink(true), style.TextColor(fg))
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
	upDown    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m21 16-4 4-4-4"/><path d="M17 20V4"/><path d="m3 8 4-4 4 4"/><path d="M7 4v16"/></svg>`))
	arrowUp   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m5 12 7-7 7 7"/><path d="M12 19V5"/></svg>`))
	arrowDown = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 5v14"/><path d="m19 12-7 7-7-7"/></svg>`))
)
