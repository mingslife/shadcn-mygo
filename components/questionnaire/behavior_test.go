package questionnaire

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func testWizard(questions []Question, state *State, props Props, submitted *bool) *ui.Tester {
	return ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(16)).Children(func() {
			WithProps(questions, state, props, func() { *submitted = true })
		})
	}, 600, 700)
}

func click(t *testing.T, tt *ui.Tester, text string) {
	t.Helper()
	if err := tt.Click(text); err != nil {
		t.Fatal(err)
	}
}

func TestRequiredFreeformAndShortcuts(t *testing.T) {
	questions := []Question{{Title: "Approach", Choices: []string{"One", "Two"}, InputLabel: "Other", Required: true}}
	s := NewState()
	done := false
	tt := testWizard(questions, s, Props{Shortcuts: "letters"}, &done)
	click(t, tt, "Submit")
	if done || !tt.HasText("Please answer this question.") {
		t.Fatal("required validation missing")
	}
	tt.Key(0, ui.KeyB)
	if ans := s.Answers.Peek(); len(ans[0]) != 1 || ans[0][0] != 1 {
		t.Fatalf("shortcut selection: %+v", ans[0])
	}
	if errs := s.Errors.Peek(); errs[0] != "" {
		t.Fatalf("shortcut did not clear the error: %q", errs[0])
	}
	field, ok := tt.AccessByRole(ui.RoleTextField, "Other")
	if !ok {
		t.Fatal("missing accessible input")
	}
	tt.ClickAt(ui.Point{X: field.Bounds.X + 10, Y: field.Bounds.Y + 10})
	tt.Type("alpha")
	if txt := s.Text.Peek(); txt[0] != "alpha" {
		t.Fatalf("freeform text: %+v", txt[0])
	}
	if ans := s.Answers.Peek(); len(ans[0]) != 0 {
		t.Fatalf("freeform did not replace choice: %+v", ans[0])
	}
	tt.Type("b")
	if txt := s.Text.Peek(); txt[0] != "alphab" {
		t.Fatalf("shortcut intercepted typing: %+v", txt[0])
	}
	click(t, tt, "One")
	if txt := s.Text.Peek(); txt[0] != "" {
		t.Fatalf("choice did not replace text: %+v", txt[0])
	}
	if ans := s.Answers.Peek(); len(ans[0]) != 1 || ans[0][0] != 0 {
		t.Fatalf("choice answer: %+v", ans[0])
	}
	click(t, tt, "Submit")
	if !done {
		t.Fatal("valid submit not reported")
	}
}

func TestDisabledSkipAndReset(t *testing.T) {
	questions := []Question{
		{Title: "First", Choices: []string{"A"}, Required: true},
		{Title: "Hidden", Disabled: true, Required: true},
		{Title: "Optional", Choices: []string{"B"}},
		{Title: "Last", Choices: []string{"C"}, Required: true},
	}
	s := NewState()
	done := false
	tt := testWizard(questions, s, Props{}, &done)
	click(t, tt, "A")
	click(t, tt, "Next")
	if s.Index.Peek() != 2 || !tt.HasText("Question 2 of 3") {
		t.Fatalf("disabled question counted or visited: index=%d", s.Index.Peek())
	}
	click(t, tt, "B")
	click(t, tt, "Skip")
	if s.Index.Peek() != 3 || !s.Skipped.Peek()[2] || s.Answered(2) {
		t.Fatalf("skip state: index=%d skipped=%v", s.Index.Peek(), s.Skipped.Peek())
	}
	click(t, tt, "Previous")
	if s.Index.Peek() != 2 {
		t.Fatalf("previous index: %d", s.Index.Peek())
	}
	saved := NewState()
	saved.Index.Set(2)
	saved.Answers.Set([][]int{{0}, nil, {0}})
	saved.Text.Set([]string{"x"})
	s.Reset(*saved)
	s.Answers.Peek()[0][0] = 9
	s.Text.Peek()[0] = "changed"
	if saved.Answers.Peek()[0][0] != 0 || saved.Text.Peek()[0] != "x" {
		t.Fatal("reset did not deep copy")
	}
}

func TestEmptyAndAllDisabled(t *testing.T) {
	s := NewState()
	done := false
	testWizard(nil, s, Props{}, &done)
	testWizard([]Question{{Disabled: true}}, s, Props{}, &done)
	if done {
		t.Fatal("empty wizard submitted")
	}
}

func TestShortcutsDoNotInterceptOtherTextFields(t *testing.T) {
	s := NewState()
	text := ui.NewSignal("")
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(16)).Children(func() {
			ui.TextInputBase(text).Label("Host input").Style(style.Width(200), style.Height(32))
			WithProps([]Question{{Title: "Choice", Choices: []string{"First", "Second"}}},
				s, Props{Shortcuts: "letters"})
		})
	}, 600, 700)
	field, ok := tt.AccessByRole(ui.RoleTextField, "Host input")
	if !ok {
		t.Fatal("host input not found")
	}
	tt.ClickAt(ui.Point{X: field.Bounds.X + 10, Y: field.Bounds.Y + 10})
	tt.Type("ab")
	if text.Peek() != "ab" || (len(s.Answers.Peek()) > 0 && len(s.Answers.Peek()[0]) > 0) {
		t.Fatalf("shortcut intercepted host typing: text=%q answers=%v", text.Peek(), s.Answers.Peek())
	}
}

func TestOptionalProgress(t *testing.T) {
	questions := []Question{{Title: "Choice", Choices: []string{"First"}}}
	for _, props := range []Props{
		{HideProgress: true},
		{Progress: func(_, _ int) { ui.Text("Custom progress") }},
	} {
		s := NewState()
		done := false
		tt := testWizard(questions, s, props, &done)
		if tt.HasText("Question 1 of 1") {
			t.Fatal("default progress should not appear when hidden or customized")
		}
	}
}
