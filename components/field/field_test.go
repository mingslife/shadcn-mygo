package field

import (
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/checkbox"
	in "github.com/mingslife/shadcn-mygo/components/input"
	"github.com/mingslife/shadcn-mygo/components/label"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestLabelClickFocusesControl(t *testing.T) {
	value := ui.NewSignal("")
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			Field(Props{Label: "Email", Description: "We never share it."}, func() ui.Element {
				return in.Input(value, in.Props{Placeholder: "m@example.com"})
			}).Style(s.Width(260))
		})
	}, 320, 240)
	info, ok := tt.AccessByRole(ui.RoleTextField, "Email")
	if !ok {
		t.Fatalf("control not named by the field label; texts %q", tt.Texts())
	}
	b := info.Bounds
	tt.ClickAt(ui.Point{X: b.X + 10, Y: b.Y - 18})
	tt.Advance(100 * time.Millisecond)
	tt.Type("hi")
	tt.Advance(100 * time.Millisecond)
	if value.Peek() != "hi" {
		t.Errorf("typing after the label click went nowhere: %q", value.Peek())
	}
}

func TestFieldOrientationsAndLabelActivation(t *testing.T) {
	for _, horizontal := range []bool{false, true} {
		t.Run(map[bool]string{false: "vertical", true: "horizontal"}[horizontal], func(t *testing.T) {
			value := ui.NewSignal("")
			tt := ui.NewTester(func() {
				theme.Apply()
				Field(Props{Label: "Account", Description: "Your account", Horizontal: horizontal}, func() ui.Element {
					return in.Input(value, in.Props{})
				}).Style(s.Width(300))
			}, 320, 200)
			input, ok := tt.AccessByRole(ui.RoleTextField, "Account")
			if !ok {
				t.Fatal("input not named by label")
			}
			caption, ok := tt.Find("Account")
			if !ok {
				t.Fatal("caption not drawn")
			}
			desc, ok := tt.Find("Your account")
			if !ok {
				t.Fatal("description not drawn")
			}
			if horizontal && !(caption.X+caption.W <= input.Bounds.X && desc.Y >= input.Bounds.Y+input.Bounds.H) {
				t.Fatalf("not horizontal with description below control: label=%+v input=%+v description=%+v", caption, input.Bounds, desc)
			}
			if !horizontal && !(caption.Y+caption.H <= input.Bounds.Y && desc.Y >= input.Bounds.Y+input.Bounds.H) {
				t.Fatalf("not vertical: label=%+v input=%+v description=%+v", caption, input.Bounds, desc)
			}
			if input.Bounds.W < 100 || input.Bounds.X+input.Bounds.W > 301 {
				t.Fatalf("input does not fit available width: %+v", input.Bounds)
			}
			tt.ClickAt(ui.Point{X: caption.X + 2, Y: caption.Y + 2})
			tt.Advance(100 * time.Millisecond)
			tt.Type("x")
			tt.Advance(100 * time.Millisecond)
			if value.Peek() != "x" {
				t.Fatalf("label did not focus input: %q", value.Peek())
			}
			if !slices.Contains(input.DescribedBy, "Your account") {
				t.Fatalf("missing description relation: %+v", input)
			}
		})
	}
}

func TestFieldLabelTogglesCheckbox(t *testing.T) {
	for _, disabled := range []bool{false, true} {
		t.Run(map[bool]string{false: "enabled", true: "disabled"}[disabled], func(t *testing.T) {
			checked := ui.NewSignal(false)
			tt := ui.NewTester(func() {
				theme.Apply()
				Field(Props{Label: "Accept", Horizontal: true, Disabled: disabled}, func() ui.Element {
					return checkbox.Checkbox(checked, checkbox.Props{Disabled: disabled})
				}).Style(s.Width(200))
			}, 240, 100)
			if _, ok := tt.AccessByRole(ui.RoleCheckBox, "Accept"); !ok {
				t.Fatal("checkbox not named by label")
			}
			b, ok := tt.Find("Accept")
			if !ok {
				t.Fatal("label not found")
			}
			tt.ClickAt(ui.Point{X: b.X + 2, Y: b.Y + 2})
			tt.Advance(100 * time.Millisecond)
			if checked.Peek() == disabled {
				t.Fatalf("checked = %v, disabled = %v", checked.Peek(), disabled)
			}
		})
	}
}

func TestFieldErrorRelationAndPrecedence(t *testing.T) {
	value := ui.NewSignal("")
	tt := ui.NewTester(func() {
		theme.Apply()
		Field(Props{Label: "Email", Description: "Helper", Error: "Invalid email"}, func() ui.Element {
			return in.Input(value, in.Props{})
		})
	}, 320, 200)
	input, ok := tt.AccessByRole(ui.RoleTextField, "Email")
	if !ok || !input.Invalid || !slices.Contains(input.ErrorMessage, "Invalid email") {
		t.Fatalf("missing invalid/error relation: %+v, found %v", input, ok)
	}
	if _, ok := tt.AccessByRole(ui.RoleAlert, "Invalid email"); !ok {
		t.Fatal("error is not an alert")
	}
	if _, ok := tt.Find("Helper"); ok {
		t.Fatal("error must replace the description")
	}
}

func TestComposableFieldAndSet(t *testing.T) {
	checked := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.Apply()
		Set("Preferences", func() {
			Group(func() {
				Root(Horizontal, func() {
					ctrl := checkbox.Checkbox(checked, checkbox.Props{})
					Content(func() {
						lbl := Label("Updates", false)
						desc := Description("Get updates", false)
						label.For(lbl, ctrl)
						ctrl.DescribedBy(desc)
					})
				})
				Separator("or")
				Title("Other")
			})
		})
	}, 320, 200)
	if _, ok := tt.AccessByRole(ui.RoleGroup, "Preferences"); !ok {
		t.Fatal("set is not a named group")
	}
	info, ok := tt.AccessByRole(ui.RoleCheckBox, "Updates")
	if !ok || !slices.Contains(info.DescribedBy, "Get updates") {
		t.Fatalf("missing composable label or description: %+v, found %v", info, ok)
	}
	b, ok := tt.Find("Updates")
	if !ok {
		t.Fatal("label not found")
	}
	tt.ClickAt(ui.Point{X: b.X + 2, Y: b.Y + 2})
	tt.Advance(100 * time.Millisecond)
	if !checked.Peek() {
		t.Fatal("composable label did not toggle checkbox")
	}
	if _, ok := tt.Find("or"); !ok {
		t.Fatal("separator caption missing")
	}
}

func TestSetWithDescription(t *testing.T) {
	for _, label := range []bool{false, true} {
		t.Run(map[bool]string{false: "legend", true: "label"}[label], func(t *testing.T) {
			tt := ui.NewTester(func() {
				theme.Apply()
				SetWith(SetProps{Legend: "Heading", Description: "Helpful text", Label: label}, func() {
					Title("First field")
				}).Style(s.Width(300))
			}, 320, 200)
			description, ok := tt.Find("Helpful text")
			if !ok {
				t.Fatal("description not found")
			}
			group, ok := tt.AccessByRole(ui.RoleGroup, "Heading")
			if !ok || !slices.Contains(group.DescribedBy, "Helpful text") {
				t.Fatalf("group is missing description relation: %+v", group)
			}
			headingOnly := ui.NewTester(func() {
				theme.Apply()
				if label {
					Title("Heading").Style(s.FixedLineHeight(20))
				} else {
					Legend("Heading").Style(s.FixedLineHeight(24))
				}
			}, 320, 100)
			heading, ok := headingOnly.Find("Heading")
			if !ok {
				t.Fatal("heading not found")
			}
			gap := description.Y - (group.Bounds.Y + heading.H)
			want := float32(4)
			if label {
				want = 6
			}
			if gap < want-0.1 || gap > want+0.1 {
				t.Fatalf("heading-description gap = %v, want %v", gap, want)
			}
			field, ok := tt.Find("First field")
			if !ok || field.Y-(description.Y+description.H) < 15.9 {
				t.Fatalf("field too close to description: %+v", field)
			}
		})
	}
}

func TestResponsiveAndEmptyError(t *testing.T) {
	if Responsive(399, 400) != Vertical || Responsive(400, 400) != Horizontal || Responsive(500, 0) != Vertical {
		t.Fatal("unexpected responsive orientation")
	}
	tt := ui.NewTester(func() {
		theme.Apply()
		if Error("").Valid() {
			t.Error("empty error returned a valid element")
		}
	}, 100, 100)
	if _, ok := tt.AccessByRole(ui.RoleAlert, ""); ok {
		t.Error("empty error produced an alert")
	}
}

func TestNovaFieldSpacing(t *testing.T) {
	tt := ui.NewTester(func() {
		theme.Apply()
		Group(func() {
			Root(Vertical, func() {
				ui.Text("First").Style(s.FixedLineHeight(20))
				ui.Text("Second").Style(s.FixedLineHeight(20))
			})
			ui.Text("Third").Style(s.FixedLineHeight(20))
		})
	}, 320, 200)
	first, ok1 := tt.Find("First")
	second, ok2 := tt.Find("Second")
	third, ok3 := tt.Find("Third")
	if !ok1 || !ok2 || !ok3 {
		t.Fatal("field content missing")
	}
	if gap := second.Y - first.Y - first.H; gap < 7.9 || gap > 8.1 {
		t.Fatalf("field gap = %v, want 8", gap)
	}
	if gap := third.Y - second.Y - second.H; gap < 19.9 || gap > 20.1 {
		t.Fatalf("group gap = %v, want 20", gap)
	}
}

func TestResponsiveRootLayout(t *testing.T) {
	for _, width := range []float32{250, 450} {
		t.Run(map[float32]string{250: "narrow", 450: "wide"}[width], func(t *testing.T) {
			tt := ui.NewTester(func() {
				theme.Apply()
				Root(Responsive(width, 400), func() {
					Title("First")
					Title("Second")
				}).Style(s.Width(width))
			}, width+20, 200)
			first, ok1 := tt.Find("First")
			second, ok2 := tt.Find("Second")
			if !ok1 || !ok2 {
				t.Fatal("field content not drawn")
			}
			if width < 400 && second.Y < first.Y+first.H {
				t.Fatalf("narrow field is not vertical: %+v %+v", first, second)
			}
			if width >= 400 && second.X < first.X+first.W {
				t.Fatalf("wide field is not horizontal: %+v %+v", first, second)
			}
		})
	}
}
