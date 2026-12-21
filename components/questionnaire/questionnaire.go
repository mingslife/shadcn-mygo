// Package questionnaire is the shadcn/ui Questionnaire for MyGo: a wizard
// of questions with single- or multi-choice answers, a progress line and
// previous / skip / next actions, submitting on the last question.
package questionnaire

import (
	"slices"
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	bt "github.com/mingslife/shadcn-mygo/components/button"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Question is one step of the wizard.
type Question struct {
	Title       string
	Description string
	Choices     []string
	// Multi lets several choices stand; false keeps one, as a radio.
	Multi bool
}

// State is the wizard's place and answers, the caller's: Answers holds
// the chosen choice indexes of each question.
type State struct {
	Index   *ui.Signal[int]
	Answers *ui.Signal[[][]int]
}

func answersEqual(a, b [][]int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !slices.Equal(a[i], b[i]) {
			return false
		}
	}
	return true
}

// NewState creates an initialized questionnaire State.
func NewState() *State {
	return &State{
		Index:   ui.NewSignal(0),
		Answers: ui.NewSignalFunc([][]int(nil), answersEqual),
	}
}

func (s *State) ensure(n int) {
	if s.Index == nil {
		s.Index = ui.NewSignal(0)
	}
	if s.Answers == nil {
		s.Answers = ui.NewSignalFunc(make([][]int, n), answersEqual)
	}
}

// Questionnaire draws the current question; optional onSubmit runs when the
// last question's Submit button is clicked.
func Questionnaire(qs []Question, st *State, onSubmit ...func()) ui.Element {
	st.ensure(len(qs))
	e := ui.Column().Style(style.Gap(16), style.Width(style.Fill))
	e.Children(func() {
		ui.Dynamic(func() {
			if len(qs) == 0 {
				return
			}
			idx := st.Index.Get()
			if idx < 0 {
				idx = 0
			}
			if idx > len(qs)-1 {
				idx = len(qs) - 1
			}
			q := qs[idx]
			last := idx == len(qs)-1

			ui.Text("Question "+strconv.Itoa(idx+1)+" of "+strconv.Itoa(len(qs))).Style(
				style.SingleLine(true), style.FontSize(12), style.FontWeight(500),
				style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.MutedForeground })),
			)
			ui.Column().Style(style.Gap(6), style.Width(style.Fill)).Children(func() {
				ui.Text(q.Title).Style(
					style.FontSize(18), style.FontWeight(600),
					style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground })),
				)
				if q.Description != "" {
					ui.Text(q.Description).Style(
						style.FontSize(14),
						style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.MutedForeground })),
					)
				}
			})
			ui.Column().Style(style.Gap(8), style.Width(style.Fill)).Children(func() {
				for j, label := range q.Choices {
					j, label := j, label
					choice(q, st, len(qs), idx, j, label)
				}
			})
			ui.Row().Style(style.Align(style.Center), style.Gap(8), style.Width(style.Fill)).Children(func() {
				bt.Button("Previous", bt.ButtonProps{
					Variant: bt.Outline, Disabled: idx == 0,
				}).OnClick(func() {
					if cur := st.Index.Peek(); cur > 0 {
						st.Index.Set(cur - 1)
					}
				})
				ui.Box().Style(style.Grow(1))
				bt.Button("Skip", bt.ButtonProps{Variant: bt.Outline}).OnClick(func() {
					if cur := st.Index.Peek(); cur < len(qs)-1 {
						st.Index.Set(cur + 1)
					}
				})
				nextLabel := "Next"
				if last {
					nextLabel = "Submit"
				}
				bt.Button(nextLabel, bt.ButtonProps{}).OnClick(func() {
					if last {
						for _, fn := range onSubmit {
							if fn != nil {
								fn()
							}
						}
					} else {
						st.Index.Set(st.Index.Peek() + 1)
					}
				})
			})
		})
	})
	return e
}

func choice(q Question, st *State, total, idx, j int, label string) {
	tk := theme.TokensOf()
	isChecked := func() bool {
		ans := st.Answers.Get()
		if idx < 0 || idx >= len(ans) {
			return false
		}
		return slices.Contains(ans[idx], j)
	}

	e := ui.Row().Style(
		style.Align(style.Center), style.Gap(10), style.Padding(10, 12),
		style.MinHeight(44), style.Width(style.Fill), style.Radius(tk.Radius),
		style.BorderWidth(1), style.Cursor(style.CursorPointer),
		style.BorderColor(func() style.Color {
			if isChecked() {
				return theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Ring })
			}
			return theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Border })
		}),
		style.Dynamic(func() style.Attr {
			if isChecked() {
				return style.Hover(style.Background(style.Transparent))
			}
			return style.Hover(style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Muted.Alpha(0.5) })))
		}),
	).FocusRing(false)

	e.Children(func() {
		radius := float32(4)
		if !q.Multi {
			radius = 999
		}
		box := ui.Row().Style(
			style.Width(16), style.Height(16), style.Align(style.Center), style.Justify(style.Center),
			style.Radius(radius), style.NoShrink(true), style.BorderWidth(1),
			style.BorderColor(func() style.Color {
				if isChecked() {
					return theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Primary })
				}
				return theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Input })
			}),
			style.Background(func() style.Color {
				if isChecked() {
					return theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Primary })
				}
				return style.Transparent
			}),
		)
		box.Children(func() {
			ui.Show(isChecked, func() {
				if q.Multi {
					ui.Icon(check).Style(
						style.FontSize(12),
						style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.PrimaryForeground })),
					)
				} else {
					ui.Box().Style(
						style.Width(6), style.Height(6), style.Radius(999),
						style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.PrimaryForeground })),
					)
				}
			})
		})
		ui.Text(label).Style(
			style.FontSize(14),
			style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground })),
			style.Grow(1), style.MinWidth(0),
		)
	})
	e.OnClick(func() {
		cur := st.Answers.Peek()
		size := max(len(cur), total)
		next := make([][]int, size)
		copy(next, cur)
		if q.Multi {
			list := slices.Clone(next[idx])
			if pos := slices.Index(list, j); pos >= 0 {
				list = slices.Delete(list, pos, pos+1)
			} else {
				list = append(list, j)
			}
			next[idx] = list
		} else {
			next[idx] = []int{j}
		}
		st.Answers.Set(next)
	})
}

var check = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20 6 9 17l-5-5"/></svg>`))
