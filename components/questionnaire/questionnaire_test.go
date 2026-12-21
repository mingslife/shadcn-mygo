package questionnaire

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

var qs = []Question{
	{Title: "Pick a plan", Description: "One choice.", Choices: []string{"Free", "Pro"}},
	{Title: "Pick add-ons", Multi: true, Choices: []string{"Support", "Backup"}},
	{Title: "All set", Choices: []string{"Yes"}},
}

func harness(s *State, submitted *bool) *ui.Tester {
	return ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(16)).Children(func() {
			Questionnaire(qs, s, func() {
				*submitted = true
			})
		})
	}, 480, 420)
}

// The wizard steps through, keeps single and multi answers apart, and
// submits on the last question.
func TestWizard(t *testing.T) {
	s := *NewState()
	submitted := false
	tt := harness(&s, &submitted)
	if !tt.HasText("Question 1 of 3") || !tt.HasText("Pick a plan") {
		t.Fatal("the first question is not drawn")
	}
	if err := tt.Click("Pro"); err != nil {
		t.Fatal(err)
	}
	if len(s.Answers.Get()[0]) != 1 || s.Answers.Get()[0][0] != 1 {
		t.Fatalf("answers[0]=%v, want [1]", s.Answers.Get()[0])
	}
	if err := tt.Click("Free"); err != nil {
		t.Fatal(err)
	}
	if len(s.Answers.Get()[0]) != 1 || s.Answers.Get()[0][0] != 0 {
		t.Fatalf("a radio kept %v, want only the last choice", s.Answers.Get()[0])
	}
	if err := tt.Click("Next"); err != nil {
		t.Fatal(err)
	}
	if s.Index.Get() != 1 || !tt.HasText("Pick add-ons") {
		t.Fatalf("next left the wizard at %d", s.Index.Get())
	}
	if err := tt.Click("Support"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Backup"); err != nil {
		t.Fatal(err)
	}
	if len(s.Answers.Get()[1]) != 2 {
		t.Fatalf("multi answers=%v, want both", s.Answers.Get()[1])
	}
	if err := tt.Click("Support"); err != nil {
		t.Fatal(err)
	}
	if len(s.Answers.Get()[1]) != 1 || s.Answers.Get()[1][0] != 1 {
		t.Fatalf("untoggle left %v, want [1]", s.Answers.Get()[1])
	}
	if err := tt.Click("Previous"); err != nil {
		t.Fatal(err)
	}
	if s.Index.Get() != 0 {
		t.Fatal("previous did not step back")
	}
	if err := tt.Click("Skip"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Skip"); err != nil {
		t.Fatal(err)
	}
	if s.Index.Get() != 2 || !tt.HasText("Submit") {
		t.Fatalf("the last question is not shown: index=%d", s.Index.Get())
	}
	if err := tt.Click("Submit"); err != nil {
		t.Fatal(err)
	}
	if !submitted {
		t.Fatal("submit did not report")
	}
}
