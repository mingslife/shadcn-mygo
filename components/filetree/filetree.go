// Package filetree is the shadcn/ui AI Elements File Tree component for MyGo:
// an interactive folder/file hierarchy with selection and collapsible directories.
package filetree

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

var (
	folderIcon  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20 20a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-7.9a2 2 0 0 1-1.69-.9L9.6 3.9A2 2 0 0 0 7.93 3H4a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2Z"/></svg>`))
	fileIcon    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/></svg>`))
	chevronIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m9 18 6-6-6-6"/></svg>`))
)

// FileTree wraps folders and files in a bordered monospace panel.
func FileTree(content func()) ui.Element {
	tk := theme.TokensOf()
	e := ui.Column().Style(
		s.Gap(2), s.Padding(8), s.Width(s.Fill),
		s.Radius(tk.Radius), s.BorderWidth(1),
		s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })),
		s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Background })),
	)
	e.Children(content)
	return e
}

// Folder renders a collapsible directory node.
func Folder(name string, open *ui.Signal[bool], content func()) ui.Element {
	if open == nil {
		open = ui.NewSignal(true)
	}
	e := ui.Column().Style(s.Gap(2), s.Width(s.Fill))
	e.Children(func() {
		row := ui.Row().Style(
			s.Align(s.Center), s.Gap(6), s.Padding(4, 6), s.Radius(6),
			s.Cursor(s.CursorPointer), s.Width(s.Fill),
			s.Hover(s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Muted.Alpha(0.6) }))),
		).FocusRing(false)
		row.Children(func() {
			ui.Icon(chevronIcon).Style(
				s.FontSize(12), s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
				ui.LivePose(func() s.Transform {
					if open.Get() {
						return s.Transform{Rotate: 90}
					}
					return s.Transform{}
				}),
			)
			ui.Icon(folderIcon).Style(s.FontSize(14), s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })))
			ui.Text(name).Style(s.FontSize(13), s.Font("monospace"), s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })))
		})
		row.OnClick(func() { open.Set(!open.Peek()) })
		ui.Show(open, func() {
			ui.Column().Style(
				s.Gap(2), s.MarginStart(11), s.PaddingStart(10), s.Width(s.Fill),
				s.BorderWidth(0, 0, 0, 1),
				s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })),
			).Children(content)
		})
	})
	return e
}

// File renders a selectable leaf file node.
func File(path, name string, selected *ui.Signal[string]) ui.Element {
	isSel := func() bool { return selected != nil && selected.Get() == path }
	row := ui.Row().Style(
		s.Align(s.Center), s.Gap(6), s.Padding(4, 6), s.Radius(6),
		s.Cursor(s.CursorPointer), s.Width(s.Fill),
		s.Background(func() s.Color {
			if isSel() {
				return theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Accent })
			}
			return s.Transparent
		}),
	).FocusRing(false)
	row.Children(func() {
		ui.Icon(fileIcon).Style(s.FontSize(14), s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })))
		ui.Text(name).Style(s.FontSize(13), s.Font("monospace"), s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })))
	})
	row.OnClick(func() {
		if selected != nil {
			selected.Set(path)
		}
	})
	return row
}
