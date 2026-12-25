// Package questionnaire is the shadcn/ui Questionnaire for MyGo: a wizard
// of questions with single- or multi-choice answers, a progress line and
// previous / skip / next actions, submitting on the last question.
package questionnaire

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	bt "github.com/mingslife/shadcn-mygo/components/button"
	"github.com/mingslife/shadcn-mygo/components/input"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Question is one step of the wizard.
type Question struct {
	Title       string
	Description string
	Choices     []string
	// Multi lets several choices stand; false keeps one, as a radio.
	Multi    bool
	Required bool
	Disabled bool
	// InputLabel enables a freeform answer and names its text field.
	InputLabel         string
	Placeholder        string
	ChoiceDescriptions []string
}

// State is the wizard's place and answers, held in signals: Answers[i] holds
// the chosen choice indexes of question i.
type State struct {
	Index   *ui.Signal[int]
	Answers *ui.Signal[[][]int]
	Text    *ui.Signal[[]string]
	Errors  *ui.Signal[[]string]
	Skipped *ui.Signal[[]bool]
}

// NewState creates an initialized questionnaire State.
func NewState() *State {
	return &State{
		Index:   ui.NewSignal(0),
		Answers: ui.NewSignalFunc([][]int(nil), answersEqual),
		Text:    ui.NewSignalFunc([]string(nil), slices.Equal[[]string]),
		Errors:  ui.NewSignalFunc([]string(nil), slices.Equal[[]string]),
		Skipped: ui.NewSignalFunc([]bool(nil), slices.Equal[[]bool]),
	}
}

func (s *State) ensure(n int) {
	if s.Index == nil {
		s.Index = ui.NewSignal(0)
	}
	if s.Answers == nil {
		s.Answers = ui.NewSignalFunc(make([][]int, n), answersEqual)
	} else if cur := s.Answers.Peek(); len(cur) < n {
		next := make([][]int, n)
		copy(next, cur)
		s.Answers.Set(next)
	}
	if s.Text == nil {
		s.Text = ui.NewSignalFunc(make([]string, n), slices.Equal[[]string])
	} else if cur := s.Text.Peek(); len(cur) < n {
		next := make([]string, n)
		copy(next, cur)
		s.Text.Set(next)
	}
	if s.Errors == nil {
		s.Errors = ui.NewSignalFunc(make([]string, n), slices.Equal[[]string])
	} else if cur := s.Errors.Peek(); len(cur) < n {
		next := make([]string, n)
		copy(next, cur)
		s.Errors.Set(next)
	}
	if s.Skipped == nil {
		s.Skipped = ui.NewSignalFunc(make([]bool, n), slices.Equal[[]bool])
	} else if cur := s.Skipped.Peek(); len(cur) < n {
		next := make([]bool, n)
		copy(next, cur)
		s.Skipped.Set(next)
	}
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

// Answered reports whether question i has a nonempty answer. Read it in a
// binding to follow the answers.
func (s *State) Answered(i int) bool {
	if i < 0 {
		return false
	}
	if a := s.Answers.Get(); i < len(a) && len(a[i]) > 0 {
		return true
	}
	if t := s.Text.Get(); i < len(t) && strings.TrimSpace(t[i]) != "" {
		return true
	}
	return false
}

// Reset replaces all state, including answers and errors, with a copy of
// saved's values.
func (s *State) Reset(saved State) {
	// A nil field in saved means the zero value, as copying the struct did.
	if saved.Index != nil {
		s.Index.Set(saved.Index.Peek())
	} else {
		s.Index.Set(0)
	}
	if saved.Answers != nil {
		src := saved.Answers.Peek()
		out := make([][]int, len(src))
		for i := range src {
			out[i] = append([]int(nil), src[i]...)
		}
		s.Answers.Set(out)
	} else {
		s.Answers.Set(nil)
	}
	if saved.Text != nil {
		s.Text.Set(append([]string(nil), saved.Text.Peek()...))
	} else {
		s.Text.Set(nil)
	}
	if saved.Errors != nil {
		s.Errors.Set(append([]string(nil), saved.Errors.Peek()...))
	} else {
		s.Errors.Set(nil)
	}
	if saved.Skipped != nil {
		s.Skipped.Set(append([]bool(nil), saved.Skipped.Peek()...))
	} else {
		s.Skipped.Set(nil)
	}
}

// Props configures the optional presentation and navigation behavior.
type Props struct {
	// Shortcuts is "letters", "numbers", or empty.
	Shortcuts                 string
	HideSkip                  bool
	HideProgress              bool
	DisableNextWhenUnanswered bool
	SubmitLabel               string
	// HideFirstPrevious omits Previous when there is no preceding question.
	HideFirstPrevious bool
	// AnimateItems fades each newly active question in, without moving actions.
	AnimateItems bool
	// Progress, if supplied, replaces the default progress indicator.
	Progress func(current, total int)
	// Actions, if supplied, places the navigation controls in a custom container.
	Actions func(content func())
}

// Questionnaire draws the active enabled question; optional onSubmit runs
// when the last question's Submit button is clicked.
func Questionnaire(qs []Question, s *State, onSubmit ...func()) ui.Element {
	return WithProps(qs, s, Props{}, onSubmit...)
}

// WithProps draws the active enabled question. The caller owns State and can
// set Index or Errors to implement controlled navigation and validation.
func WithProps(qs []Question, s *State, p Props, onSubmit ...func()) ui.Element {
	c := ui.Current()
	s.ensure(len(qs))
	e := ui.Column().Style(style.Gap(16), style.Width(style.Fill))
	if len(qs) == 0 {
		s.Index.Set(0)
		return e
	}
	e.Children(func() {
		ui.Dynamic(func() {
			index := s.Index.Get()
			if index < 0 {
				index = 0
			}
			if index > len(qs)-1 {
				index = len(qs) - 1
			}
			if qs[index].Disabled {
				next := enabled(qs, index, 1)
				if next < 0 {
					next = enabled(qs, index, -1)
				}
				if next >= 0 {
					s.Index.Set(next)
				}
				return
			}
			q := qs[index]
			prev, next := enabled(qs, index, -1), enabled(qs, index, 1)
			current, total := 0, 0
			for i := range qs {
				if !qs[i].Disabled {
					total++
					if i <= index {
						current++
					}
				}
			}
			if !p.HideProgress {
				if p.Progress != nil {
					p.Progress(current, total)
				} else {
					ui.Row().Role(ui.RoleProgress).Range(0, float64(total), float64(current)).
						Label("Questionnaire progress").Children(func() {
						ui.Text("Question "+strconv.Itoa(current)+" of "+strconv.Itoa(total)).
							Style(style.SingleLine(true), style.FontSize(12), style.FontWeight(500),
								style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.MutedForeground })))
					})
				}
			}
			itemAttrs := []style.Attr{style.Gap(16), style.Width(style.Fill)}
			if p.AnimateItems {
				fade := ui.NewAnimated(0, ui.Animation{Duration: 300 * time.Millisecond, Ease: ui.CubicBezier(0.4, 0, 0.2, 1)})
				itemAttrs = append(itemAttrs, style.Opacity(fade.Get))
				ui.Effect(func() { fade.Set(1) })
			}
			item := ui.Column().Style(itemAttrs...)
			item.Children(func() {
				ui.Column().Style(style.Gap(6), style.Width(style.Fill)).Children(func() {
					ui.Text(q.Title).Style(style.FontSize(16), style.FontWeight(500),
						style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground })))
					if q.Description != "" {
						ui.Text(q.Description).Style(style.FontSize(14),
							style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.MutedForeground })))
					}
				})
				groupAttrs := []style.Attr{style.Gap(8), style.Width(style.Fill)}
				group := ui.Column().Style(groupAttrs...).Label(q.Title)
				if q.Multi || len(q.Choices) == 0 {
					group.Role(ui.RoleGroup)
				} else {
					group.Role(ui.RoleRadioGroup)
				}
				group.Children(func() {
					for j, label := range q.Choices {
						j, label := j, label
						choice(q, s, index, j, label, p.Shortcuts)
					}
					if q.InputLabel != "" {
						initText := ""
						if cur := s.Text.Get(); index < len(cur) {
							initText = cur[index]
						}
						text := ui.NewSignalFunc(initText, nil)
						ui.Watch(text.Get, func(v, _ string) {
							cur := s.Text.Peek()
							if index < len(cur) {
								nextText := append([]string(nil), cur...)
								nextText[index] = v
								s.Text.Set(nextText)
							}
							if !q.Multi && strings.TrimSpace(v) != "" {
								curAns := s.Answers.Peek()
								if index < len(curAns) && len(curAns[index]) > 0 {
									nextAns := append([][]int(nil), curAns...)
									nextAns[index] = nil
									s.Answers.Set(nextAns)
								}
							}
							errs := s.Errors.Peek()
							if index < len(errs) && errs[index] != "" {
								nextErr := append([]string(nil), errs...)
								nextErr[index] = ""
								s.Errors.Set(nextErr)
							}
							sk := s.Skipped.Peek()
							if index < len(sk) && sk[index] {
								nextSk := append([]bool(nil), sk...)
								nextSk[index] = false
								s.Skipped.Set(nextSk)
							}
						})
						field := input.Input(text, input.Props{
							Placeholder: q.Placeholder,
							Invalid:     false,
						}).Style(style.Width(style.Fill)).Label(q.InputLabel)
						// Invalid state follows the question's error text.
						_ = field
					}
					if p.Shortcuts != "" {
						ui.DynamicOn(s.Index.Get, func(i int) {
							if i < 0 || i >= len(qs) {
								return
							}
							qq := qs[i]
							for j := range qq.Choices {
								j := j
								var key ui.Key
								switch {
								case p.Shortcuts == "letters" && j < 26:
									key = ui.KeyA + ui.Key(j)
								case p.Shortcuts == "numbers" && j < 9:
									key = ui.Key1 + ui.Key(j)
								default:
									continue
								}
								ui.Shortcut(0, key, func() {
									if ui.Current().ShortcutRepeated() {
										return
									}
									selectChoice(qq, s, i, j)
								})
							}
						})
					}
				})
				ui.Show(func() bool {
					errs := s.Errors.Get()
					return index < len(errs) && errs[index] != ""
				}, func() {
					ui.Text(func() string {
						errs := s.Errors.Get()
						if index < len(errs) {
							return errs[index]
						}
						return ""
					}).Style(style.FontSize(13), style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Destructive })))
				})
			})
			actions := func() {
				if prev >= 0 || !p.HideFirstPrevious {
					previous := bt.Button("Previous", bt.ButtonProps{
						Variant: bt.Outline, Disabled: prev < 0,
					})
					previous.OnClick(func() {
						if dest := enabled(qs, index, -1); dest >= 0 {
							s.Index.Set(dest)
						}
					})
				}
				ui.Box().Style(style.Grow(1))
				if !p.HideSkip && !q.Required && next >= 0 {
					skip := bt.Button("Skip", bt.ButtonProps{Variant: bt.Outline})
					skip.OnClick(func() {
						curAns := s.Answers.Peek()
						if index < len(curAns) {
							nextAns := append([][]int(nil), curAns...)
							nextAns[index] = nil
							s.Answers.Set(nextAns)
						}
						curText := s.Text.Peek()
						if index < len(curText) {
							nextText := append([]string(nil), curText...)
							nextText[index] = ""
							s.Text.Set(nextText)
						}
						curErr := s.Errors.Peek()
						if index < len(curErr) {
							nextErr := append([]string(nil), curErr...)
							nextErr[index] = ""
							s.Errors.Set(nextErr)
						}
						curSk := s.Skipped.Peek()
						if index < len(curSk) {
							nextSk := append([]bool(nil), curSk...)
							nextSk[index] = true
							s.Skipped.Set(nextSk)
						}
						s.Index.Set(next)
					})
				}
				nextLabel := "Next"
				if next < 0 {
					nextLabel = "Submit"
					if p.SubmitLabel != "" {
						nextLabel = p.SubmitLabel
					}
				}
				action := bt.Button(nextLabel, bt.ButtonProps{})
				if p.DisableNextWhenUnanswered {
					action.Disabled(func() bool { return !s.Answered(index) })
				}
				action.OnClick(func() {
					if q.Required && !s.Answered(index) {
						curErr := s.Errors.Peek()
						nextErr := make([]string, max(len(curErr), index+1))
						copy(nextErr, curErr)
						nextErr[index] = "Please answer this question."
						s.Errors.Set(nextErr)
						return
					}
					if next < 0 {
						for _, fn := range onSubmit {
							if fn != nil {
								fn()
							}
						}
					} else {
						s.Index.Set(next)
					}
				})
			}
			if p.Actions != nil {
				p.Actions(actions)
			} else {
				ui.Row().Style(style.Align(style.Center), style.Gap(8), style.Width(style.Fill)).Children(actions)
			}
			_ = c
		})
	})
	return e
}

func enabled(qs []Question, from, direction int) int {
	for i := from + direction; i >= 0 && i < len(qs); i += direction {
		if !qs[i].Disabled {
			return i
		}
	}
	return -1
}

func selectChoice(q Question, s *State, index, j int) {
	cur := s.Answers.Peek()
	size := max(len(cur), index+1)
	next := make([][]int, size)
	copy(next, cur)
	if q.Multi {
		list := slices.Clone(next[index])
		if pos := slices.Index(list, j); pos >= 0 {
			list = slices.Delete(list, pos, pos+1)
		} else {
			list = append(list, j)
		}
		next[index] = list
	} else {
		next[index] = []int{j}
		if curText := s.Text.Peek(); index < len(curText) && curText[index] != "" {
			nextText := append([]string(nil), curText...)
			nextText[index] = ""
			s.Text.Set(nextText)
		}
	}
	s.Answers.Set(next)
	if curErr := s.Errors.Peek(); index < len(curErr) && curErr[index] != "" {
		nextErr := append([]string(nil), curErr...)
		nextErr[index] = ""
		s.Errors.Set(nextErr)
	}
	if curSk := s.Skipped.Peek(); index < len(curSk) && curSk[index] {
		nextSk := append([]bool(nil), curSk...)
		nextSk[index] = false
		s.Skipped.Set(nextSk)
	}
}

func choice(q Question, s *State, index, j int, label, mode string) {
	tk := theme.TokensOf()
	isChecked := func() bool {
		ans := s.Answers.Get()
		return index < len(ans) && slices.Contains(ans[index], j)
	}
	isInvalid := func() bool {
		errs := s.Errors.Get()
		return index < len(errs) && errs[index] != ""
	}
	e := ui.ButtonBase().Style(
		style.Align(style.Center), style.Gap(10), style.Padding(10, 12), style.MinHeight(44),
		style.Width(style.Fill), style.Radius(tk.Radius), style.BorderWidth(1),
		style.Cursor(style.CursorPointer),
		style.BorderColor(func() style.Color {
			if isChecked() {
				return theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Primary.Alpha(0.4) })
			}
			if isInvalid() {
				return theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Destructive })
			}
			return theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Border })
		}),
		style.Background(func() style.Color {
			if isChecked() {
				return theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Muted })
			}
			return style.Transparent
		}),
		style.Hover(style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Muted.Alpha(0.5) }))),
	).Label(label).FocusRing(false)
	e.Checked(isChecked).Invalid(isInvalid)
	if q.Multi {
		e.Role(ui.RoleCheckBox)
	} else {
		e.Role(ui.RoleRadio)
	}
	e.Children(func() {
		// The indicator: a dot for a radio, a check for a checkbox.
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
					ui.Icon(check).Style(style.FontSize(12),
						style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.PrimaryForeground })))
				} else {
					ui.Box().Style(style.Width(6), style.Height(6), style.Radius(999),
						style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.PrimaryForeground })))
				}
			})
		})
		col := ui.Column().Style(style.Gap(3), style.Grow(1), style.MinWidth(0))
		col.Children(func() {
			ui.Text(label).Style(style.FontSize(14),
				style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground })))
			if j < len(q.ChoiceDescriptions) && q.ChoiceDescriptions[j] != "" {
				ui.Text(q.ChoiceDescriptions[j]).Style(style.FontSize(14),
					style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.MutedForeground })))
			}
		})
		badge := func(text string) {
			ui.Row().Style(
				style.Width(20), style.Height(20), style.Align(style.Center), style.Justify(style.Center),
				style.Radius(6), style.BorderWidth(1),
				style.BorderColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Input })),
				style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Background })),
			).Children(func() {
				ui.Text(text).Style(style.FontSize(10), style.FontWeight(500),
					style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.MutedForeground })))
			})
		}
		if mode == "letters" && j < 26 {
			badge(string(rune('A' + j)))
		} else if mode == "numbers" && j < 9 {
			badge(strconv.Itoa(j + 1))
		}
	})
	e.OnClick(func() {
		selectChoice(q, s, index, j)
	})
}

var check = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20 6 9 17l-5-5"/></svg>`))
