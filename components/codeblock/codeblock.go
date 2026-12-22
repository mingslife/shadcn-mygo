// Package codeblock is the shadcn/ui Code Block for MyGo: a rounded muted
// box with a title bar, monospaced lines — optionally numbered, wrapped,
// height-capped and marked as added, removed or highlighted — copy and
// floating actions, and a footer.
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
	// Added washes the line and marks it +, as a diff's addition.
	Added
	// Removed tints the line red and marks it −, as a diff's removal.
	Removed
	// Highlighted washes the line, as a callout.
	Highlighted
)

// Props configures the block, as the docs' variant and size.
type Props struct {
	// Destructive tones the block for errors: a red wash, ring and text.
	Destructive bool
	// Small tightens the padding and drops the code to 12px, for tool
	// output in a Trace.
	Small bool
}

// blockCtx carries the block's props to the parts built inside it, as the
// docs' group data attributes do. Children build synchronously, so a stack
// scoped to the With call is enough.
type blockCtx struct {
	p         Props
	hasHeader bool
	capped    bool
	block     ui.Element
}

var blocks []*blockCtx

func current() *blockCtx {
	if len(blocks) == 0 {
		return nil
	}
	return blocks[len(blocks)-1]
}

// CodeBlock draws the default box; build Header, Content and Footer inside.
func CodeBlock(c *ui.Context, content func()) ui.Element {
	return With(c, Props{}, content)
}

// surfaceOf is the block's fill: muted, or a destructive wash for errors.
func surfaceOf(tk *theme.Tokens, p Props) ui.Color {
	if p.Destructive {
		wash := float32(0.05)
		if tk.Dark {
			wash = 0.1
		}
		return theme.Over(tk.Background, tk.Destructive.Alpha(wash))
	}
	return tk.Muted
}

// With draws the box under p: the rounded surface holding the parts. No
// border — the surface alone carries the block, as the docs' panel.
func With(c *ui.Context, p Props, content func()) ui.Element {
	tk := theme.TokensOf(c)
	surface := surfaceOf(tk, p)
	radius := float32(16)
	if p.Small {
		radius = 12
	}
	e := ui.Column(c).Gap(0).FillWidth().Radius(radius).Clip().Background(surface)
	ctx := &blockCtx{p: p, block: e}
	blocks = append(blocks, ctx)
	e.Children(content)
	blocks = blocks[:len(blocks)-1]
	return e
}

// metrics holds the size's paddings and fonts, as cn-code-block's sm rules.
type metrics struct {
	px, pt, fontSize, titleSize, glyph float32
}

func metricsOf(small bool) metrics {
	if small {
		return metrics{px: 12, pt: 12, fontSize: 12, titleSize: 12, glyph: 14}
	}
	return metrics{px: 16, pt: 16, fontSize: 14, titleSize: 14, glyph: 16}
}

// Header draws the title row: an optional icon, the file's name, and the
// actions at the end. A long title truncates.
func Header(c *ui.Context, title string, icon *ui.SVG, actions func()) ui.Element {
	tk := theme.TokensOf(c)
	ctx := current()
	p := Props{}
	if ctx != nil {
		p = ctx.p
		ctx.hasHeader = true
	}
	m := metricsOf(p.Small)
	fg := tk.Foreground
	if p.Destructive {
		fg = tk.Destructive
	}
	e := ui.Row(c).AlignItems(ui.Center).Gap(8).PaddingX(m.px).PaddingTop(m.pt).
		FillWidth().Shrink(0)
	e.Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(6).Grow(1).MinWidth(0).Children(func() {
			if icon != nil {
				ui.Icon(c, icon).FontSize(m.glyph).TextColor(tk.MutedForeground).Shrink(0)
			}
			ui.Text(c, title).SingleLine().FontSize(m.titleSize).FontWeight(500).
				TextColor(fg)
		})
		if actions != nil {
			ui.Row(c).AlignItems(ui.Center).Gap(4).Shrink(0).Children(actions)
		}
	})
	return e
}

// FloatingActions floats the actions at the block's top end, shown while
// the block is hovered, as CodeBlockActions directly inside CodeBlock.
func FloatingActions(c *ui.Context, actions func()) ui.Element {
	tk := theme.TokensOf(c)
	ctx := current()
	if ctx == nil || !ctx.block.Hovered() {
		return ui.Element{}
	}
	off := float32(12)
	if ctx.p.Small {
		off = 8
	}
	e := ui.Row(c).Absolute().Top(off).End(off).AlignItems(ui.Center).Gap(4).
		Padding(2).Radius(8).Background(tk.Background).
		Border(1, tk.Foreground.Alpha(0.1))
	e.Children(actions)
	return e
}

// actionShell builds the header action's box: a 24px fully-rounded ghost
// button with a foreground wash on hover — the same shell wrap, download
// and copy share, so their size, color and hover match.
func actionShell(c *ui.Context, title string) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.Row(c).Size(24, 24).Center().Radius(12).
		Cursor(ui.CursorPointer).FocusRing(false).Shrink(0).Label(title)
	if e.Hovered() {
		wash := float32(0.05)
		if tk.Dark {
			wash = 0.1
		}
		e.Background(tk.Foreground.Alpha(wash))
	}
	return e
}

// ActionButton draws a circular ghost icon action, as the wrap or download
// button in the header; the caller reads Clicked on the returned element.
// Its icon matches CopyButton's: 14px, in the muted-foreground color.
func ActionButton(c *ui.Context, icon *ui.SVG, title string) ui.Element {
	tk := theme.TokensOf(c)
	e := actionShell(c, title)
	e.Children(func() {
		ui.Icon(c, icon).FontSize(14).TextColor(tk.MutedForeground)
	})
	return e
}

// CopyButton draws the ghost copy action: it puts value on the clipboard
// and shows a check for two seconds. Copied reports the click.
func CopyButton(c *ui.Context, value string) (ui.Element, bool) {
	tk := theme.TokensOf(c)
	e := actionShell(c, "Copy")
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
	// LineNumbers draws the gutter, starting at StartLine (1 when 0); the
	// gutter grows to fit the widest number.
	LineNumbers bool
	StartLine   int
	// States marks lines by index, as a diff does; missing entries are plain.
	States map[int]LineState
	// Wrap folds long lines instead of clipping them.
	Wrap bool
	// MaxHeight caps the content; it scrolls inside the block. 0 is uncapped.
	MaxHeight float32
}

// Content draws the code: one monospaced line per newline of code.
func Content(c *ui.Context, code string, p ContentProps) ui.Element {
	tk := theme.TokensOf(c)
	ctx := current()
	bp := Props{}
	hasHeader := false
	if ctx != nil {
		bp, hasHeader = ctx.p, ctx.hasHeader
	}
	m := metricsOf(bp.Small)
	start := p.StartLine
	if start == 0 {
		start = 1
	}
	fg := tk.Foreground
	if bp.Destructive {
		fg = tk.Destructive
	}
	pt := m.pt
	if hasHeader {
		pt = 8
		if bp.Small {
			pt = 6
		}
	}
	lines := strings.Split(strings.TrimSuffix(code, "\n"), "\n")
	gutter := float32(24)
	if p.LineNumbers {
		widest := strconv.Itoa(start + len(lines) - 1)
		gutter = max(24, float32(len(widest))*m.fontSize*0.62)
	}
	build := func() {
		// user-select: the code drags a selection, Cmd+C copies it; the
		// gutter and diff markers stay out, so the copy is clean.
		col := ui.Column(c).Gap(0).PaddingY(pt).PaddingBottom(m.pt).Shrink(0).Selectable()
		if p.Wrap {
			col.FillWidth()
		}
		col.Children(func() {
			for i, line := range lines {
				i, line := i, line
				row := ui.Row(c).Gap(12).PaddingX(m.px).Shrink(0)
				if st := p.States[i]; st != Plain {
					switch st {
					case Added, Highlighted:
						row.Background(tk.Foreground.Alpha(0.05))
					case Removed:
						row.Background(tk.Destructive.Alpha(0.1))
					}
				}
				row.Children(func() {
					if st := p.States[i]; st == Added || st == Removed {
						marker, mc := "+", tk.MutedForeground
						if st == Removed {
							marker, mc = "−", tk.Destructive
						}
						ui.Text(c, marker).Absolute().Left(4).Font("monospace").
							FontSize(m.fontSize).LineHeight(1.625).TextColor(mc).Unselectable()
					}
					if p.LineNumbers {
						ui.Text(c, strconv.Itoa(start+i)).SingleLine().Font("monospace").
							FontSize(m.fontSize).LineHeight(1.625).
							TextColor(tk.MutedForeground).Shrink(0).
							Width(gutter).TextAlign(ui.End).Unselectable()
					}
					t := ui.Text(c, line).Font("monospace").FontSize(m.fontSize).
						LineHeight(1.625).TextColor(fg)
					if p.Wrap {
						t.Grow(1).MinWidth(0)
					} else {
						// Full natural width: the row scrolls, no ellipsis.
						t.SingleLine().Shrink(0)
					}
				})
			}
		})
	}
	body := func() ui.Element {
		if p.Wrap {
			e := ui.Column(c).FillWidth()
			e.Children(build)
			return e
		}
		// scroll-fade-x: long lines scroll sideways; the edges fade over
		// the first and last 96px of scroll, the resting end stays crisp.
		// The fade paints surface-colored gradients over the ends rather
		// than masking: a mask composites every line on its own, and a
		// dozen full-width code lines make each frame heavy; two gradient
		// rects over the uniform surface look the same and stay cheap.
		s := ui.ScrollHorizontal(c).FillWidth().Scrollbars(false)
		state := ui.Local(s, "hscroll", func() ui.ScrollState { return ui.ScrollState{} })
		s.TrackScroll(state)
		s.Children(build)
		surface := surfaceOf(tk, bp)
		s.DrawOver(func(pt *ui.Painter, r ui.Rect) {
			at := func(v float32) float32 { return max(0, min(1, v)) }
			fs := at(state.X / 96)
			fe := at((state.MaxX - state.X) / 96)
			w := min(0.12*r.W, 40)
			if fs > 0 {
				pt.FillGradient(ui.Rect{X: r.X, Y: r.Y, W: w, H: r.H}, ui.LinearGradient{
					From: surface.Alpha(fs), To: surface.Alpha(0), Angle: 90,
				}, 0)
			}
			if fe > 0 {
				pt.FillGradient(ui.Rect{X: r.X + r.W - w, Y: r.Y, W: w, H: r.H}, ui.LinearGradient{
					From: surface.Alpha(0), To: surface.Alpha(fe), Angle: 90,
				}, 0)
			}
		})
		return s
	}
	if p.MaxHeight > 0 {
		if ctx != nil {
			ctx.capped = true
		}
		e := ui.Scroll(c).MaxHeight(p.MaxHeight).FillWidth().Shrink(0)
		state := ui.Local(e, "scroll", func() ui.ScrollState { return ui.ScrollState{} })
		e.TrackScroll(state)
		e.Children(func() { body() })
		return e
	}
	return body()
}

// Footer draws the bottom row, as the slot for a Show More button.
func Footer(c *ui.Context, content func()) ui.Element {
	ctx := current()
	small := ctx != nil && ctx.p.Small
	m := metricsOf(small)
	e := ui.Row(c).AlignItems(ui.Center).Gap(8).PaddingX(m.px).PaddingBottom(m.pt).
		FillWidth().Shrink(0)
	// Uncapped content keeps 16 of bottom padding; pull the footer up into
	// it. A capped block scrolls to its edge, so the footer sits below.
	if ctx == nil || !ctx.capped {
		e.MarginTop(-8)
	}
	e.Children(content)
	return e
}

var (
	copyIcon  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect width="14" height="14" x="8" y="8" rx="2" ry="2"/><path d="M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2"/></svg>`))
	checkIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20 6 9 17l-5-5"/></svg>`))
)
