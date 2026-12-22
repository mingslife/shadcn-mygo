package questionnaire

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func testWizard(questions []Question, state *State, props Props, submitted *bool) *ui.Tester {
	return ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Padding(16).Children(func() {
			if _, done := WithProps(c, questions, state, props); done {
				*submitted = true
			}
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
	var s State
	done := false
	tt := testWizard(questions, &s, Props{Shortcuts: "letters"}, &done)
	click(t, tt, "Submit")
	if done || !tt.HasText("Please answer this question.") {
		t.Fatal("required validation missing")
	}
	tt.Key(0, ui.KeyB)
	if len(s.Answers[0]) != 1 || s.Answers[0][0] != 1 || s.Errors[0] != "" {
		t.Fatalf("shortcut selection: %+v", s)
	}
	field, ok := tt.AccessByRole(ui.RoleTextField, "Other")
	if !ok {
		t.Fatal("missing accessible input")
	}
	tt.ClickAt(field.Bounds.X+10, field.Bounds.Y+10)
	tt.Type("alpha")
	if s.Text[0] != "alpha" || len(s.Answers[0]) != 0 {
		t.Fatalf("freeform did not replace choice: %+v", s)
	}
	tt.Type("b")
	if s.Text[0] != "alphab" || len(s.Answers[0]) != 0 {
		t.Fatalf("shortcut intercepted typing: %+v", s)
	}
	click(t, tt, "One")
	if s.Text[0] != "" || s.Answers[0][0] != 0 {
		t.Fatalf("choice did not replace text: %+v", s)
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
	var s State
	done := false
	tt := testWizard(questions, &s, Props{}, &done)
	click(t, tt, "A")
	click(t, tt, "Next")
	if s.Index != 2 || !tt.HasText("Question 2 of 3") {
		t.Fatalf("disabled question counted or visited: %+v", s)
	}
	click(t, tt, "B")
	click(t, tt, "Skip")
	if s.Index != 3 || !s.Skipped[2] || s.Answered(2) {
		t.Fatalf("skip state: %+v", s)
	}
	click(t, tt, "Previous")
	if s.Index != 2 {
		t.Fatalf("previous index: %d", s.Index)
	}
	saved := State{Index: 2, Answers: [][]int{{0}, nil, {0}}, Text: []string{"x"}}
	s.Reset(saved)
	s.Answers[0][0] = 9
	s.Text[0] = "changed"
	if saved.Answers[0][0] != 0 || saved.Text[0] != "x" {
		t.Fatal("reset did not deep copy")
	}
}

func TestEmptyAndAllDisabled(t *testing.T) {
	var s State
	done := false
	testWizard(nil, &s, Props{}, &done)
	testWizard([]Question{{Disabled: true}}, &s, Props{}, &done)
	if done {
		t.Fatal("empty wizard submitted")
	}
}

func TestShortcutsDoNotInterceptOtherTextFields(t *testing.T) {
	var s State
	text := ""
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Padding(16).Children(func() {
			ui.TextInputBase(c, &text).Label("Host input").Width(200).Height(32)
			WithProps(c, []Question{{Title: "Choice", Choices: []string{"First", "Second"}}},
				&s, Props{Shortcuts: "letters"})
		})
	}, 600, 700)
	field, ok := tt.AccessByRole(ui.RoleTextField, "Host input")
	if !ok {
		t.Fatal("host input not found")
	}
	tt.ClickAt(field.Bounds.X+10, field.Bounds.Y+10)
	tt.Type("ab")
	if text != "ab" || len(s.Answers[0]) != 0 {
		t.Fatalf("shortcut intercepted host typing: text=%q answers=%v", text, s.Answers)
	}
}

func TestOptionalProgress(t *testing.T) {
	questions := []Question{{Title: "Choice", Choices: []string{"First"}}}
	for _, props := range []Props{
		{HideProgress: true},
		{Progress: func(c *ui.Context, _, _ int) { ui.Text(c, "Custom progress") }},
	} {
		var s State
		done := false
		tt := testWizard(questions, &s, props, &done)
		if tt.HasText("Question 1 of 1") {
			t.Fatal("default progress should not appear when hidden or customized")
		}
	}
}
