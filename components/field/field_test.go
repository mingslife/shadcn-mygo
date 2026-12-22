package field

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/checkbox"
	in "github.com/mingslife/shadcn-mygo/components/input"
	"github.com/mingslife/shadcn-mygo/components/label"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestLabelClickFocusesControl(t *testing.T) {
	value := ""
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Children(func() {
			Field(c, Props{Label: "Email", Description: "We never share it."}, func() ui.Element {
				return in.Input(c, &value, in.Props{Placeholder: "m@example.com"})
			}).Width(260)
		})
	}, 320, 240)
	info, ok := tt.AccessByRole(ui.RoleTextField, "Email")
	if !ok {
		t.Fatalf("control not named by the field label; texts %q", tt.Texts())
	}
	b := info.Bounds
	tt.Press(b.X+10, b.Y-18)
	tt.Release(b.X+10, b.Y-18)
	tt.Advance(100 * time.Millisecond)
	tt.Type("hi")
	tt.Advance(100 * time.Millisecond)
	if value != "hi" {
		t.Errorf("typing after the label click went nowhere: %q", value)
	}
}

func TestFieldOrientationsAndLabelActivation(t *testing.T) {
	for _, horizontal := range []bool{false, true} {
		t.Run(map[bool]string{false: "vertical", true: "horizontal"}[horizontal], func(t *testing.T) {
			value := ""
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Apply(c)
				Field(c, Props{Label: "Account", Description: "Your account", Horizontal: horizontal}, func() ui.Element {
					return in.Input(c, &value, in.Props{})
				}).Width(300)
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
			tt.Press(caption.X+2, caption.Y+2)
			tt.Release(caption.X+2, caption.Y+2)
			tt.Advance(100 * time.Millisecond)
			tt.Type("x")
			tt.Advance(100 * time.Millisecond)
			if value != "x" {
				t.Fatalf("label did not focus input: %q", value)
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
			checked := false
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Apply(c)
				Field(c, Props{Label: "Accept", Horizontal: true, Disabled: disabled}, func() ui.Element {
					return checkbox.Checkbox(c, &checked, checkbox.Props{Disabled: disabled})
				}).Width(200)
			}, 240, 100)
			if _, ok := tt.AccessByRole(ui.RoleCheckBox, "Accept"); !ok {
				t.Fatal("checkbox not named by label")
			}
			b, ok := tt.Find("Accept")
			if !ok {
				t.Fatal("label not found")
			}
			tt.Press(b.X+2, b.Y+2)
			tt.Release(b.X+2, b.Y+2)
			tt.Advance(100 * time.Millisecond)
			if checked == disabled {
				t.Fatalf("checked = %v, disabled = %v", checked, disabled)
			}
		})
	}
}

func TestFieldErrorRelationAndPrecedence(t *testing.T) {
	value := ""
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		Field(c, Props{Label: "Email", Description: "Helper", Error: "Invalid email"}, func() ui.Element {
			return in.Input(c, &value, in.Props{})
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
	checked := false
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		Set(c, "Preferences", func() {
			Group(c, func() {
				Root(c, Horizontal, func() {
					ctrl := checkbox.Checkbox(c, &checked, checkbox.Props{})
					Content(c, func() {
						lbl := Label(c, "Updates", false)
						desc := Description(c, "Get updates", false)
						label.For(lbl, ctrl)
						ctrl.DescribedBy(desc)
					})
				})
				Separator(c, "or")
				Title(c, "Other")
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
	tt.Press(b.X+2, b.Y+2)
	tt.Release(b.X+2, b.Y+2)
	tt.Advance(100 * time.Millisecond)
	if !checked {
		t.Fatal("composable label did not toggle checkbox")
	}
	if _, ok := tt.Find("or"); !ok {
		t.Fatal("separator caption missing")
	}
}

func TestSetWithDescription(t *testing.T) {
	for _, label := range []bool{false, true} {
		t.Run(map[bool]string{false: "legend", true: "label"}[label], func(t *testing.T) {
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Apply(c)
				SetWith(c, SetProps{Legend: "Heading", Description: "Helpful text", Label: label}, func() {
					Title(c, "First field")
				}).Width(300)
			}, 320, 200)
			description, ok := tt.Find("Helpful text")
			if !ok {
				t.Fatal("description not found")
			}
			group, ok := tt.AccessByRole(ui.RoleGroup, "Heading")
			if !ok || !slices.Contains(group.DescribedBy, "Helpful text") {
				t.Fatalf("group is missing description relation: %+v", group)
			}
			headingOnly := ui.NewTester(func(c *ui.Context) {
				theme.Apply(c)
				if label {
					Title(c, "Heading").FixedLineHeight(20)
				} else {
					Legend(c, "Heading").FixedLineHeight(24)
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
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		if Error(c, "").Valid() {
			t.Error("empty error returned a valid element")
		}
	}, 100, 100)
	if _, ok := tt.AccessByRole(ui.RoleAlert, ""); ok {
		t.Error("empty error produced an alert")
	}
}

func TestResponsiveRootLayout(t *testing.T) {
	for _, width := range []float32{250, 450} {
		t.Run(map[float32]string{250: "narrow", 450: "wide"}[width], func(t *testing.T) {
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Apply(c)
				Root(c, Responsive(width, 400), func() {
					Title(c, "First")
					Title(c, "Second")
				}).Width(width)
			}, int(width)+20, 200)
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
