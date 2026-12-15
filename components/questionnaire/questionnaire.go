// Package questionnaire is the shadcn/ui Questionnaire for MyGo: a wizard
// of questions with single- or multi-choice answers, a progress line and
// previous / skip / next actions, submitting on the last question.
package questionnaire

import (
	"strconv"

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

// State is the wizard's place and answers, the caller's: Answers[i] holds
// the chosen choice indexes of question i.
type State struct {
	Index   int
	Answers [][]int
}

// Questionnaire draws the current question; submitted reports the last
// question's Submit click.
func Questionnaire(c *ui.Context, qs []Question, s *State) (ui.Element, bool) {
	tk := theme.TokensOf(c)
	for len(s.Answers) < len(qs) {
		s.Answers = append(s.Answers, nil)
	}
	if s.Index < 0 {
		s.Index = 0
	}
	if s.Index > len(qs)-1 {
		s.Index = len(qs) - 1
	}
	q := qs[s.Index]
	last := s.Index == len(qs)-1
	e := ui.Column(c).Gap(16).FillWidth()
	submitted := false
	e.Children(func() {
		ui.Text(c, "Question "+strconv.Itoa(s.Index+1)+" of "+strconv.Itoa(len(qs))).
			SingleLine().FontSize(12).FontWeight(500).TextColor(tk.MutedForeground)
		ui.Column(c).Gap(6).FillWidth().Children(func() {
			ui.Text(c, q.Title).FontSize(18).FontWeight(600).TextColor(tk.Foreground)
			if q.Description != "" {
				ui.Text(c, q.Description).FontSize(14).TextColor(tk.MutedForeground)
			}
		})
		ui.Column(c).Gap(8).FillWidth().Children(func() {
			for j, label := range q.Choices {
				j, label := j, label
				choice(c, q, s, j, label, tk)
			}
		})
		ui.Row(c).AlignItems(ui.Center).Gap(8).FillWidth().Children(func() {
			prev := bt.Button(c, "Previous", bt.ButtonProps{
				Variant: bt.Outline, Disabled: s.Index == 0,
			})
			if prev.Clicked() && s.Index > 0 {
				s.Index--
			}
			ui.Box(c).Grow(1)
			skip := bt.Button(c, "Skip", bt.ButtonProps{Variant: bt.Outline})
			if skip.Clicked() && !last {
				s.Index++
			}
			nextLabel := "Next"
			if last {
				nextLabel = "Submit"
			}
			next := bt.Button(c, nextLabel, bt.ButtonProps{})
			if next.Clicked() {
				if last {
					submitted = true
				} else {
					s.Index++
				}
			}
		})
	})
	return e, submitted
}

func choice(c *ui.Context, q Question, s *State, j int, label string, tk *theme.Tokens) {
	checked := false
	for _, a := range s.Answers[s.Index] {
		if a == j {
			checked = true
			break
		}
	}
	e := ui.Row(c).AlignItems(ui.Center).Gap(10).Padding(10, 12).MinHeight(44).
		FillWidth().Radius(tk.Radius).Border(1, tk.Border).
		Cursor(ui.CursorPointer).FocusRing(false)
	if checked {
		e.Border(1, tk.Ring)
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
		ui.Text(c, label).FontSize(14).TextColor(tk.Foreground).Grow(1).MinWidth(0)
	})
	if e.Clicked() {
		if q.Multi {
			list := s.Answers[s.Index]
			out := list[:0]
			found := false
			for _, a := range list {
				if a == j {
					found = true
					continue
				}
				out = append(out, a)
			}
			if !found {
				out = append(out, j)
			}
			s.Answers[s.Index] = out
		} else {
			s.Answers[s.Index] = []int{j}
		}
		c.Invalidate()
	}
}

var check = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20 6 9 17l-5-5"/></svg>`))
