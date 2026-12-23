// Package codeblock is the shadcn/ui Code Block for MyGo: a rounded muted
// box with a title bar, monospaced lines — optionally numbered, wrapped,
// height-capped and marked as added, removed or highlighted — copy and
// floating actions, and a footer.
package codeblock

import (
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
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
	hovered   *ui.Signal[bool]
}

var blocks []*blockCtx

func current() *blockCtx {
	if len(blocks) == 0 {
		return nil
	}
	return blocks[len(blocks)-1]
}

// CodeBlock draws the default box; build Header, Content and Footer inside.
func CodeBlock(content func()) ui.Element {
	return With(Props{}, content)
}

// surfaceOf is the block's fill: muted, or a destructive wash for errors.
func surfaceOf(tk *theme.Tokens, p Props) style.Color {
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
func With(p Props, content func()) ui.Element {
	radius := float32(16)
	if p.Small {
		radius = 12
	}
	hovered := ui.NewSignal(false)
	e := ui.Column().Style(
		style.Gap(0), style.Width(style.Fill), style.Radius(radius), style.Overflow(style.Clip),
		style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return surfaceOf(t, p) })),
	)
	e.OnHover(func(in bool) { hovered.Set(in) })
	ctx := &blockCtx{p: p, hovered: hovered}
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
func Header(title string, icon *ui.SVG, actions func()) ui.Element {
	ctx := current()
	p := Props{}
	if ctx != nil {
		p = ctx.p
		ctx.hasHeader = true
	}
	m := metricsOf(p.Small)
	fg := theme.Adaptive(func(t *theme.Tokens) style.Color {
		if p.Destructive {
			return t.Destructive
		}
		return t.Foreground
	})
	e := ui.Row().Style(style.Align(style.Center), style.Gap(8), style.Padding(m.pt, m.px, 0, m.px), style.Width(style.Fill), style.NoShrink(true))
	e.Children(func() {
		ui.Row().Style(style.Align(style.Center), style.Gap(6), style.Grow(1), style.MinWidth(0)).Children(func() {
			if icon != nil {
				ui.Icon(icon).Style(
					style.FontSize(m.glyph),
					style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.MutedForeground })),
					style.NoShrink(true),
				)
			}
			ui.Text(title).Style(style.SingleLine(true), style.FontSize(m.titleSize), style.FontWeight(500), style.TextColor(fg))
		})
		if actions != nil {
			ui.Row().Style(style.Align(style.Center), style.Gap(4), style.NoShrink(true)).Children(actions)
		}
	})
	return e
}

// FloatingActions floats the actions at the block's top end, shown while
// the block is hovered, as CodeBlockActions directly inside CodeBlock.
func FloatingActions(actions func()) {
	ctx := current()
	if ctx == nil || ctx.hovered == nil {
		return
	}
	off := float32(12)
	if ctx.p.Small {
		off = 8
	}
	ui.Show(ctx.hovered, func() {
		ui.Row().Style(
			style.Position(style.Absolute), style.Top(off), style.InsetEnd(off),
			style.Align(style.Center), style.Gap(4), style.Padding(2), style.Radius(8),
			style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Background })),
			style.BorderWidth(1),
			style.BorderColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground.Alpha(0.1) })),
		).Children(actions)
	})
}

// actionShell builds the header action's box: a 24px fully-rounded ghost
// button with a foreground wash on hover — the same shell wrap, download
// and copy share, so their size, color and hover match.
func actionShell(title string) ui.Element {
	return ui.Row().Style(
		style.Width(24), style.Height(24), style.Align(style.Center), style.Justify(style.Center),
		style.Radius(12), style.Cursor(style.CursorPointer), style.NoShrink(true),
		style.Hover(style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color {
			if t.Dark {
				return t.Foreground.Alpha(0.1)
			}
			return t.Foreground.Alpha(0.05)
		}))),
	).FocusRing(false).Label(title)
}

// ActionButton draws a circular ghost icon action, as the wrap or download
// button in the header; attach OnClick on the returned element.
func ActionButton(icon *ui.SVG, title string) ui.Element {
	e := actionShell(title)
	e.Children(func() {
		ui.Icon(icon).Style(
			style.FontSize(14),
			style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.MutedForeground })),
		)
	})
	return e
}

// CopyButton draws the ghost copy action: it puts value on the clipboard
// and shows a check for two seconds.
func CopyButton(value string) ui.Element {
	c := ui.Current()
	copied := ui.NewSignal(false)
	var cancel func()
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})

	e := actionShell("Copy")
	e.Label(func() string {
		if copied.Get() {
			return "Copied"
		}
		return "Copy"
	})
	e.OnClick(func() {
		c.WriteClipboard(value)
		copied.Set(true)
		if cancel != nil {
			cancel()
		}
		cancel = c.After(2*time.Second, func() {
			copied.Set(false)
		})
	})
	e.Children(func() {
		ui.Icon(func() *ui.SVG {
			if copied.Get() {
				return checkIcon
			}
			return copyIcon
		}).Style(
			style.FontSize(14),
			style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.MutedForeground })),
		)
	})
	return e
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
func Content(code string, p ContentProps) ui.Element {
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
	fg := theme.Adaptive(func(t *theme.Tokens) style.Color {
		if bp.Destructive {
			return t.Destructive
		}
		return t.Foreground
	})
	muted := theme.Adaptive(func(t *theme.Tokens) style.Color { return t.MutedForeground })
	destructive := theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Destructive })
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
		colAttrs := []style.Attr{style.Gap(0), style.Padding(pt, 0, m.pt, 0), style.NoShrink(true)}
		if p.Wrap {
			colAttrs = append(colAttrs, style.Width(style.Fill))
		}
		col := ui.Column().Style(colAttrs...).Selectable()
		col.Children(func() {
			for i, line := range lines {
				i, line := i, line
				rowAttrs := []style.Attr{style.Gap(12), style.Padding(0, m.px, 0, m.px), style.NoShrink(true)}
				if st := p.States[i]; st != Plain {
					switch st {
					case Added, Highlighted:
						rowAttrs = append(rowAttrs, style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground.Alpha(0.05) })))
					case Removed:
						rowAttrs = append(rowAttrs, style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Destructive.Alpha(0.1) })))
					}
				}
				row := ui.Row().Style(rowAttrs...)
				row.Children(func() {
					if st := p.States[i]; st == Added || st == Removed {
						marker, mc := "+", muted
						if st == Removed {
							marker, mc = "−", destructive
						}
						ui.Text(marker).Style(style.Position(style.Absolute), style.Left(4), style.Font("monospace"), style.FontSize(m.fontSize), style.LineHeight(1.625), style.TextColor(mc)).Unselectable()
					}
					if p.LineNumbers {
						ui.Text(strconv.Itoa(start+i)).Style(style.SingleLine(true), style.Font("monospace"), style.FontSize(m.fontSize), style.LineHeight(1.625), style.TextColor(muted), style.NoShrink(true), style.Width(gutter), style.TextAlign(style.End)).Unselectable()
					}
					tAttrs := []style.Attr{style.Font("monospace"), style.FontSize(m.fontSize), style.LineHeight(1.625), style.TextColor(fg)}
					if p.Wrap {
						tAttrs = append(tAttrs, style.Grow(1), style.MinWidth(0))
					} else {
						tAttrs = append(tAttrs, style.SingleLine(true), style.Shrink(0))
					}
					ui.Text(line).Style(tAttrs...)
				})
			}
		})
	}
	body := func() ui.Element {
		if p.Wrap {
			e := ui.Column().Style(style.Width(style.Fill))
			e.Children(build)
			return e
		}
		s := ui.ScrollView().Style(style.Direction(style.Horizontal), style.Overflow(style.ScrollX), style.Width(style.Fill)).Scrollbars(false)
		state := ui.NewScrollState()
		s.TrackScroll(state)
		s.Children(build)
		s.DrawOver(func(pt *ui.Painter, r ui.Rect) {
			surface := theme.Adaptive(func(t *theme.Tokens) style.Color { return surfaceOf(t, bp) })
			at := func(v float32) float32 { return max(0, min(1, v)) }
			fs := at(state.X() / 96)
			fe := at((state.MaxX() - state.X()) / 96)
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
		e := ui.ScrollView().Style(style.MaxHeight(p.MaxHeight), style.Width(style.Fill), style.NoShrink(true))
		state := ui.NewScrollState()
		e.TrackScroll(state)
		e.Children(func() { body() })
		return e
	}
	return body()
}

// Footer draws the bottom row, as the slot for a Show More button.
func Footer(content func()) ui.Element {
	ctx := current()
	small := ctx != nil && ctx.p.Small
	m := metricsOf(small)
	attrs := []style.Attr{
		style.Align(style.Center), style.Gap(8),
		style.Padding(0, m.px, m.pt, m.px), style.Width(style.Fill), style.NoShrink(true),
	}
	if ctx == nil || !ctx.capped {
		attrs = append(attrs, style.Margin(-8, 0, 0, 0))
	}
	e := ui.Row().Style(attrs...)
	e.Children(content)
	return e
}

var (
	copyIcon  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect width="14" height="14" x="8" y="8" rx="2" ry="2"/><path d="M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2"/></svg>`))
	checkIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20 6 9 17l-5-5"/></svg>`))
)
