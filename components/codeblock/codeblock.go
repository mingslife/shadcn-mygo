// Package codeblock is the shadcn/ui Code Block for MyGo: a bordered box
// with a title bar, monospaced lines — optionally numbered and marked as
// added, removed or highlighted — a copy button, and a footer.
package codeblock

import (
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// LineState marks a line of a diff or a highlight.
type LineState int

const (
	// Plain is an unmarked line.
	Plain LineState = iota
	// Added tints the line green, as a diff's +.
	Added
	// Removed tints the line red, as a diff's −.
	Removed
	// Highlighted fills the line with the muted color.
	Highlighted
)

// CodeBlock draws the box; build Header, Content and Footer inside content.
func CodeBlock(c *ui.Context, content func()) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.Column(c).Gap(0).FillWidth().Radius(tk.Radius+2).Clip().
		Border(1, tk.Border).Background(tk.Background)
	e.Children(content)
	return e
}

// Header draws the title bar: the file's name at the start and actions at
// the end, shown while the block is hovered or holds the focus.
func Header(c *ui.Context, title string, actions func()) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.Row(c).AlignItems(ui.Center).Gap(8).Height(40).PaddingX(12).
		FillWidth().Shrink(0).Background(tk.Muted.Alpha(0.5)).
		BorderWidth(0, 0, 1, 0).BorderColor(tk.Border)
	show := actions != nil && (e.Hovered() || e.Focused())
	e.Children(func() {
		ui.Text(c, title).SingleLine().Grow(1).FontSize(13).FontWeight(500).
			TextColor(tk.MutedForeground)
		if show {
			ui.Row(c).AlignItems(ui.Center).Gap(4).Shrink(0).Children(actions)
		}
	})
	return e
}

// CopyButton draws the ghost copy action: it puts value on the clipboard
// and shows a check for two seconds. Copied reports the click.
func CopyButton(c *ui.Context, value string) (ui.Element, bool) {
	tk := theme.TokensOf(c)
	e := ui.Row(c).Size(24, 24).Center().Radius(tk.Radius - 4).
		Cursor(ui.CursorPointer).FocusRing(false).Shrink(0).Label("Copy")
	if e.Hovered() {
		e.Background(tk.Muted)
	}
	until := ui.Local(e, "copiedUntil", func() time.Time { return time.Time{} })
	copied := c.Now().Before(*until)
	if copied {
		c.After(time.Until(*until))
	}
	clicked := e.Clicked()
	if clicked {
		c.WriteClipboard(value)
		*until = c.Now().Add(2 * time.Second)
		copied = true
		c.After(2 * time.Second)
	}
	icon := copyIcon
	if copied {
		icon = checkIcon
		e.Label("Copied")
	}
	e.Children(func() {
		ui.Icon(c, icon).FontSize(14).TextColor(tk.MutedForeground)
	})
	return e, clicked
}

// ContentProps configures the code lines.
type ContentProps struct {
	// LineNumbers draws the gutter, starting at StartLine (1 when 0).
	LineNumbers bool
	StartLine   int
	// States marks lines by index, as a diff does; missing entries are plain.
	States map[int]LineState
	// Wrap folds long lines instead of clipping them.
	Wrap bool
}

// Content draws the code: one monospaced 13 line per newline of code.
func Content(c *ui.Context, code string, p ContentProps) ui.Element {
	tk := theme.TokensOf(c)
	start := p.StartLine
	if start == 0 {
		start = 1
	}
	e := ui.Column(c).Gap(0).FillWidth().PaddingY(12).Clip()
	e.Children(func() {
		for i, line := range strings.Split(strings.TrimSuffix(code, "\n"), "\n") {
			row := ui.Row(c).Gap(12).PaddingX(16).MinHeight(20).FillWidth().Shrink(0)
			if st := p.States[i]; st != Plain {
				switch st {
				case Added:
					row.Background(ui.RGBA(34, 197, 94, 0.12))
				case Removed:
					row.Background(tk.Destructive.Alpha(0.1))
				case Highlighted:
					row.Background(tk.Muted)
				}
			}
			i, line := i, line
			row.Children(func() {
				if p.LineNumbers {
					ui.Text(c, strconv.Itoa(start+i)).SingleLine().Font("monospace").
						FontSize(12).TextColor(tk.MutedForeground.Alpha(0.7)).
						Width(24).TextAlign(ui.End)
				}
				t := ui.Text(c, line).Font("monospace").FontSize(13).
					TextColor(tk.Foreground).Grow(1).MinWidth(0)
				if !p.Wrap {
					t.SingleLine()
				}
			})
		}
	})
	return e
}

// Footer draws the bottom bar.
func Footer(c *ui.Context, content func()) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.Row(c).AlignItems(ui.Center).Gap(8).Height(36).PaddingX(12).
		FillWidth().Shrink(0).BorderWidth(1, 0, 0, 0).BorderColor(tk.Border)
	e.Children(content)
	return e
}

var (
	copyIcon  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect width="14" height="14" x="8" y="8" rx="2" ry="2"/><path d="M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2"/></svg>`))
	checkIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20 6 9 17l-5-5"/></svg>`))
)
