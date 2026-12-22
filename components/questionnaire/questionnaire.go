// Package questionnaire is the shadcn/ui Questionnaire for MyGo: a wizard
// of questions with single- or multi-choice answers, a progress line and
// previous / skip / next actions, submitting on the last question.
package questionnaire

import (
	"strconv"
	"strings"
	"time"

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

// State is the wizard's place and answers, the caller's: Answers[i] holds
// the chosen choice indexes of question i.
type State struct {
	Index   int
	Answers [][]int
	Text    []string
	Errors  []string
	Skipped []bool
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
	Progress func(c *ui.Context, current, total int)
	// Actions, if supplied, places the navigation controls in a custom container.
	Actions func(c *ui.Context, content func())
}

// Questionnaire preserves the original, optional-question API.
func Questionnaire(c *ui.Context, qs []Question, s *State) (ui.Element, bool) {
	return WithProps(c, qs, s, Props{})
}

// Answered reports whether a question has a nonempty answer.
func (s *State) Answered(i int) bool {
	return i >= 0 && (i < len(s.Answers) && len(s.Answers[i]) > 0 ||
		i < len(s.Text) && strings.TrimSpace(s.Text[i]) != "")
}

// Reset replaces all state, including answers and errors, with a deep copy.
func (s *State) Reset(saved State) {
	*s = saved
	s.Answers = make([][]int, len(saved.Answers))
	for i := range saved.Answers {
		s.Answers[i] = append([]int(nil), saved.Answers[i]...)
	}
	s.Text = append([]string(nil), saved.Text...)
	s.Errors = append([]string(nil), saved.Errors...)
	s.Skipped = append([]bool(nil), saved.Skipped...)
}

// WithProps draws the active enabled question. The caller owns State and can
// set Index or Errors to implement controlled navigation and validation.
func WithProps(c *ui.Context, qs []Question, s *State, p Props) (ui.Element, bool) {
	tk := theme.TokensOf(c)
	for len(s.Answers) < len(qs) {
		s.Answers = append(s.Answers, nil)
	}
	for len(s.Text) < len(qs) {
		s.Text = append(s.Text, "")
	}
	for len(s.Errors) < len(qs) {
		s.Errors = append(s.Errors, "")
	}
	for len(s.Skipped) < len(qs) {
		s.Skipped = append(s.Skipped, false)
	}
	e := ui.Column(c).Gap(16).FillWidth()
	if len(qs) == 0 {
		s.Index = 0
		return e, false
	}
	s.Index = max(0, min(s.Index, len(qs)-1))
	if qs[s.Index].Disabled {
		next := enabled(qs, s.Index, 1)
		if next < 0 {
			next = enabled(qs, s.Index, -1)
		}
		if next < 0 {
			return e, false
		}
		s.Index = next
	}
	index := s.Index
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
	submitted := false
	e.Children(func() {
		if !p.HideProgress {
			if p.Progress != nil {
				p.Progress(c, current, total)
			} else {
				ui.Row(c).Role(ui.RoleProgress).Range(0, float64(total), float64(current)).
					Label("Questionnaire progress").Children(func() {
					ui.Text(c, "Question "+strconv.Itoa(current)+" of "+strconv.Itoa(total)).
						SingleLine().FontSize(12).FontWeight(500).TextColor(tk.MutedForeground)
				})
			}
		}
		item := ui.Column(c).Gap(16).FillWidth()
		if p.AnimateItems {
			opacity := item.Keyframes(index, []ui.Keyframe{{At: 0, Value: 0}, {At: 300 * time.Millisecond, Value: 1, Ease: ui.CubicBezier(0.4, 0, 0.2, 1)}}, ui.KeyframeOptions{})
			item.Opacity(opacity)
		}
		item.Children(func() {
			ui.Column(c).Gap(6).FillWidth().Children(func() {
				ui.Text(c, q.Title).FontSize(16).FontWeight(500).TextColor(tk.Foreground)
				if q.Description != "" {
					ui.Text(c, q.Description).FontSize(14).TextColor(tk.MutedForeground)
				}
			})
			group := ui.Column(c).Gap(8).FillWidth().Label(q.Title)
			if q.Multi || len(q.Choices) == 0 {
				group.Role(ui.RoleGroup)
			} else {
				group.Role(ui.RoleRadioGroup)
			}
			group.Children(func() {
				for j, label := range q.Choices {
					j, label := j, label
					choice(c, q, s, index, j, label, p.Shortcuts, tk)
				}
				if q.InputLabel != "" {
					field := input.Input(c, &s.Text[index], input.Props{Placeholder: q.Placeholder, Invalid: s.Errors[index] != ""}).FillWidth().Label(q.InputLabel)
					if field.Changed() {
						if !q.Multi && strings.TrimSpace(s.Text[index]) != "" {
							s.Answers[index] = nil
						}
						s.Errors[index] = ""
						s.Skipped[index] = false
					}
					if !field.Focused() {
						shortcuts(c, q, s, index, p.Shortcuts)
					}
				} else {
					shortcuts(c, q, s, index, p.Shortcuts)
				}
			})
			if s.Errors[index] != "" {
				ui.Text(c, s.Errors[index]).FontSize(13).TextColor(tk.Destructive)
			}
		})
		actions := func() {
			if prev >= 0 || !p.HideFirstPrevious {
				previous := bt.Button(c, "Previous", bt.ButtonProps{
					Variant: bt.Outline, Disabled: prev < 0,
				})
				if previous.Clicked() {
					s.Index = enabled(qs, index, -1)
					c.Invalidate()
				}
			}
			ui.Box(c).Grow(1)
			if !p.HideSkip && !q.Required && next >= 0 {
				skip := bt.Button(c, "Skip", bt.ButtonProps{Variant: bt.Outline})
				if skip.Clicked() {
					s.Answers[index] = nil
					s.Text[index] = ""
					s.Errors[index] = ""
					s.Skipped[index] = true
					s.Index = next
					c.Invalidate()
				}
			}
			nextLabel := "Next"
			if next < 0 {
				nextLabel = "Submit"
				if p.SubmitLabel != "" {
					nextLabel = p.SubmitLabel
				}
			}
			action := bt.Button(c, nextLabel, bt.ButtonProps{Disabled: p.DisableNextWhenUnanswered && !s.Answered(index)})
			if action.Clicked() {
				if q.Required && !s.Answered(index) {
					s.Errors[index] = "Please answer this question."
				} else if next < 0 {
					submitted = true
				} else {
					s.Index = next
				}
				c.Invalidate()
			}
		}
		if p.Actions != nil {
			p.Actions(c, actions)
		} else {
			ui.Row(c).AlignItems(ui.Center).Gap(8).FillWidth().Children(actions)
		}
	})
	return e, submitted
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
	if q.Multi {
		list := s.Answers[index]
		out := list[:0]
		found := false
		for _, a := range list {
			if a == j {
				found = true
			} else {
				out = append(out, a)
			}
		}
		if !found {
			out = append(out, j)
		}
		s.Answers[index] = out
	} else {
		s.Answers[index] = []int{j}
		s.Text[index] = ""
	}
	s.Errors[index] = ""
	s.Skipped[index] = false
}

func shortcuts(c *ui.Context, q Question, s *State, index int, mode string) {
	// Do not consume unmodified letters or numbers while any text field
	// in the host window has focus.
	if c.FocusTakesText() {
		return
	}
	for j := range q.Choices {
		var key ui.Key
		switch {
		case mode == "letters" && j < 26:
			key = ui.KeyA + ui.Key(j)
		case mode == "numbers" && j < 9:
			key = ui.Key1 + ui.Key(j)
		default:
			continue
		}
		if c.Shortcut(0, key) && !c.ShortcutRepeated() {
			selectChoice(q, s, index, j)
			c.Invalidate()
		}
	}
}

func choice(c *ui.Context, q Question, s *State, index, j int, label, mode string, tk *theme.Tokens) {
	checked := false
	for _, a := range s.Answers[index] {
		if a == j {
			checked = true
			break
		}
	}
	e := ui.ButtonBase(c).AlignItems(ui.Center).Gap(10).Padding(10, 12).MinHeight(44).
		FillWidth().Radius(tk.Radius).Border(1, tk.Border).
		Cursor(ui.CursorPointer).Label(label).Checked(checked).Invalid(s.Errors[index] != "")
	if q.Multi {
		e.Role(ui.RoleCheckBox)
	} else {
		e.Role(ui.RoleRadio)
	}
	if checked {
		e.Border(1, tk.Primary.Alpha(0.4)).Background(tk.Muted)
	} else if e.Hovered() {
		e.Background(tk.Muted.Alpha(0.5))
	}
	e.Children(func() {
		// The indicator: a dot for a radio, a check for a checkbox.
		radius := float32(4)
		if !q.Multi {
			radius = 999
		}
		box := ui.Row(c).Size(16, 16).Center().Radius(radius).Shrink(0).
			Border(1, tk.Input)
		if checked {
			box.Background(tk.Primary).Border(1, tk.Primary)
		}
		box.Children(func() {
			if !checked {
				return
			}
			if q.Multi {
				ui.Icon(c, check).FontSize(12).TextColor(tk.PrimaryForeground)
			} else {
				ui.Box(c).Size(6, 6).Radius(999).Background(tk.PrimaryForeground)
			}
		})
		ui.Column(c).Gap(3).Grow(1).MinWidth(0).Children(func() {
			ui.Text(c, label).FontSize(14).TextColor(tk.Foreground)
			if j < len(q.ChoiceDescriptions) && q.ChoiceDescriptions[j] != "" {
				ui.Text(c, q.ChoiceDescriptions[j]).FontSize(14).TextColor(tk.MutedForeground)
			}
		})
		if mode == "letters" && j < 26 {
			ui.Row(c).Size(20, 20).Center().Radius(6).Border(1, tk.Input).Background(tk.Background).
				Children(func() { ui.Text(c, string(rune('A'+j))).FontSize(10).FontWeight(500).TextColor(tk.MutedForeground) })
		}
		if mode == "numbers" && j < 9 {
			ui.Row(c).Size(20, 20).Center().Radius(6).Border(1, tk.Input).Background(tk.Background).
				Children(func() { ui.Text(c, strconv.Itoa(j+1)).FontSize(10).FontWeight(500).TextColor(tk.MutedForeground) })
		}
	})
	if e.Clicked() {
		selectChoice(q, s, index, j)
		c.Invalidate()
	}
}

var check = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20 6 9 17l-5-5"/></svg>`))
