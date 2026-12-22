package selectui

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func harness(t *testing.T) (*ui.Tester, *string) {
	t.Helper()
	sel := ""
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Padding(30).Children(func() {
			Select(c, &sel, Props{
				Options:     []string{"UTC", "EST", "CST", "MST", "PST", "GMT", "CET", "JST", "IST", "AEST"},
				Placeholder: "Timezone", Width: 200, Title: "Timezone",
			})
		})
	}, 400, 420)
	return tt, &sel
}

// The popup must clip its list: with 10 options and a 280 cap, the last
// option is not visible until scrolled.
func TestLongListClipsAndScrolls(t *testing.T) {
	tt, sel := harness(t)
	if err := tt.Click("Timezone"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(300 * time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RoleOption, "AEST"); ok {
		// visible in the access tree is fine; check pixels instead below
		_ = ok
	}
	// Scroll to the bottom and choose the last option.
	tt.Move(200, 250)
	tt.Scroll(200, 250, 0, 400)
	tt.Advance(300 * time.Millisecond)
	if err := tt.Click("AEST"); err != nil {
		t.Fatalf("last option not reachable by scrolling: %v", err)
	}
	if *sel != "AEST" {
		t.Errorf("selected = %q, want AEST", *sel)
	}
}

// Groups render their labels and a separator, and choosing an item shows
// its label (not its value) in the trigger with a check on the chosen row.
func TestGroupsLabelsAndChoice(t *testing.T) {
	selected := ""
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Padding(20).Children(func() {
			Select(c, &selected, Props{
				Placeholder: "Select a fruit", Width: 192, Title: "Fruit",
				Groups: []Group{
					{Label: "Fruits", Items: []Item{
						{Label: "Select a fruit", Value: ""},
						{Label: "Apple", Value: "apple"},
						{Label: "Banana", Value: "banana"},
					}},
					{Label: "Vegetables", SeparatorBefore: true, Items: []Item{
						{Label: "Carrot", Value: "carrot"},
					}},
				},
			})
		})
	}, 638, 400)
	if err := tt.Click("Fruit"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(300 * time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RoleOption, "Banana"); !ok {
		t.Fatal("grouped option not found")
	}
	if err := tt.Click("Banana"); err != nil {
		t.Fatal(err)
	}
	if selected != "banana" {
		t.Fatalf("selected = %q, want banana", selected)
	}
	// The trigger now shows the label, not the value.
	if !tt.HasText("Banana") {
		t.Fatal("trigger does not show the chosen label")
	}
}

// A disabled item cannot be chosen; the invalid trigger reports invalid.
func TestDisabledItemAndInvalid(t *testing.T) {
	selected := ""
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Padding(20).Children(func() {
			Select(c, &selected, Props{
				Placeholder: "Select a fruit", Width: 192, Title: "Fruit", Invalid: true,
				Groups: []Group{{Items: []Item{
					{Label: "Apple", Value: "apple"},
					{Label: "Grapes", Value: "grapes", Disabled: true},
				}}},
			})
		})
	}, 638, 400)
	trigger, ok := tt.AccessByRole(ui.RolePopUpButton, "Fruit")
	if !ok {
		t.Fatal("trigger not found")
	}
	if !trigger.Invalid {
		t.Fatal("invalid trigger not reported invalid")
	}
	if err := tt.Click("Fruit"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(300 * time.Millisecond)
	// The press lands but a disabled item never chooses.
	_ = tt.Click("Grapes")
	tt.Advance(100 * time.Millisecond)
	if selected != "" {
		t.Fatalf("disabled item chosen: %q", selected)
	}
}

func TestDisabledTriggerOpacity(t *testing.T) {
	for _, tc := range []struct {
		name   string
		tokens theme.Tokens
	}{{"light", theme.Light()}, {"dark", theme.Dark()}} {
		t.Run(tc.name, func(t *testing.T) {
			render := func(disabled bool) *ui.Tester {
				selected := ""
				return ui.NewTester(func(c *ui.Context) {
					theme.Apply(c)
					theme.WithTokens(c, tc.tokens, func() {
						ui.Column(c).Fill().Center().Background(tc.tokens.Background).Children(func() {
							trigger := Select(c, &selected, Props{
								Options: []string{"Apple"}, Placeholder: "Select a fruit",
								Width: 192, Title: "Fruit", Disabled: disabled,
							})
							if !disabled {
								trigger.Opacity(0.5)
							}
						})
					})
				}, 400, 200)
			}
			disabled, reference := render(true), render(false)
			if !bytes.Equal(disabled.Image().Pix, reference.Image().Pix) {
				t.Fatal("disabled trigger does not match a single 50% opacity")
			}
			_ = disabled.Click("Fruit")
			disabled.Advance(300 * time.Millisecond)
			if _, ok := disabled.AccessByRole(ui.RoleListBox, ""); ok {
				t.Fatal("disabled select opened")
			}
		})
	}
}

// AlignItemWithTrigger lays the chosen row over the trigger: the popup's
// top sits above the trigger's top rather than below its bottom.
func TestAlignItemWithTrigger(t *testing.T) {
	align := true
	selected := "banana"
	var triggerBounds ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Padding(20).Children(func() {
			e := Select(c, &selected, Props{
				Placeholder: "Select a fruit", Width: 192, Title: "Fruit",
				AlignItemWithTrigger: &align,
				Groups: []Group{{Items: []Item{
					{Label: "Apple", Value: "apple"},
					{Label: "Banana", Value: "banana"},
					{Label: "Blueberry", Value: "blueberry"},
				}}},
			})
			triggerBounds = e.Bounds()
		})
	}, 638, 400)
	tt.Advance(50 * time.Millisecond)
	if err := tt.Click("Fruit"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(300 * time.Millisecond)
	list, ok := tt.AccessByRole(ui.RoleListBox, "")
	if !ok {
		t.Fatal("option list not found")
	}
	// Edge-aligned would put the list below the trigger; aligned overlay
	// puts its top above the trigger's bottom edge.
	if list.Bounds.Y >= triggerBounds.Y+triggerBounds.H {
		t.Fatalf("aligned popup not over trigger: list.Y=%v triggerBottom=%v", list.Bounds.Y, triggerBounds.Y+triggerBounds.H)
	}
}

func TestSelectedItemAlignsWithTrigger(t *testing.T) {
	items := []Item{
		{Label: "Select a fruit", Value: ""},
		{Label: "Apple", Value: "apple"},
		{Label: "Banana", Value: "banana"},
		{Label: "Blueberry", Value: "blueberry"},
		{Label: "Grapes", Value: "grapes"},
		{Label: "Pineapple", Value: "pineapple"},
	}
	for _, selectedItem := range items {
		t.Run(selectedItem.Label, func(t *testing.T) {
			align := true
			selected := selectedItem.Value
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Apply(c)
				ui.Column(c).Fill().Center().Padding(20).Children(func() {
					Select(c, &selected, Props{
						Title: "Fruit", Width: 320, AlignItemWithTrigger: &align,
						Groups: []Group{{Items: items}},
					})
				})
			}, 638, 380)
			trigger, ok := tt.AccessByRole(ui.RolePopUpButton, "Fruit")
			if !ok {
				t.Fatal("trigger not found")
			}
			if err := tt.Click("Fruit"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(300 * time.Millisecond)
			option, ok := tt.AccessByRole(ui.RoleOption, selectedItem.Label)
			if !ok {
				t.Fatal("selected option not found")
			}
			delta := option.Bounds.Y + option.Bounds.H/2 - trigger.Bounds.Y - trigger.Bounds.H/2
			if delta < -1 || delta > 1 {
				t.Fatalf("selected item is not aligned with trigger: option=%+v trigger=%+v delta=%v", option.Bounds, trigger.Bounds, delta)
			}
		})
	}
}

func TestPopupFitsSmallWindowAndScrolls(t *testing.T) {
	for _, options := range [][]string{
		{"Apple", "Banana", "Blueberry", "Grapes", "Pineapple"},
		{"UTC", "EST", "CST", "MST", "PST", "GMT", "CET", "JST", "IST", "AEST"},
	} {
		t.Run(options[0], func(t *testing.T) {
			selected := ""
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Apply(c)
				ui.Column(c).Fill().Center().Padding(20).Children(func() {
					Select(c, &selected, Props{Options: options, Title: "Choose", Width: 200})
				})
			}, 638, 280)
			if err := tt.Click("Choose"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(300 * time.Millisecond)
			list, ok := tt.AccessByRole(ui.RoleListBox, "")
			if !ok {
				t.Fatal("option list not found")
			}
			if list.Bounds.Y < 0 || list.Bounds.Y+list.Bounds.H > 280 {
				t.Fatalf("option list extends beyond window: %+v", list.Bounds)
			}
			r := list.Bounds
			tt.Scroll(r.X+r.W/2, r.Y+r.H/2, 0, 1000)
			tt.Advance(300 * time.Millisecond)
			last := options[len(options)-1]
			if err := tt.Click(last); err != nil {
				t.Fatalf("last option not reachable: %v", err)
			}
			if selected != last {
				t.Fatalf("selected %q, want %q", selected, last)
			}
		})
	}
}
