package item

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// A row item puts its title and description beside the media, with the actions
// at the far end, and an outlined item draws its border.
func TestRowItem(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Width(420).Padding(16).Children(func() {
			Item(c, Props{Variant: Outline, Group: Row, Title: "Security"}, func() {
				Media(c, func() {
					ui.Box(c).Size(32, 32).Radius(6).
						Background(theme.TokensOf(c).Muted)
				})
				Content(c, func() {
					Title(c, "Two-factor authentication")
					Description(c, "Add a second step to your sign-in.")
				})
				Actions(c, func() {
					ui.Button(c, "Enable")
				})
			})
		})
	}, 480, 200)
	title, ok := tt.Find("Two-factor authentication")
	if !ok {
		t.Fatal("the title is not drawn")
	}
	desc, ok := tt.Find("Add a second step to your sign-in.")
	if !ok {
		t.Fatal("the description is not drawn")
	}
	if desc.Y <= title.Y {
		t.Errorf("the description is at y=%v, not below the title at y=%v", desc.Y, title.Y)
	}
	action, ok := tt.Find("Enable")
	if !ok {
		t.Fatal("the action is not drawn")
	}
	if action.X <= title.X {
		t.Errorf("the action is at x=%v, not at the row's end past x=%v", action.X, title.X)
	}
	// The outline is a hairline at the item's top edge, darker than the page:
	// look for it above the title, past the item's padding.
	img := tt.Image()
	found := false
	for y := int(title.Y); y > 0 && y > int(title.Y)-30; y-- {
		if p := img.RGBAAt(int(title.X), y); p.R < 245 {
			found = true
			break
		}
	}
	if !found {
		t.Error("the outlined item draws no border above its title")
	}
}

// A column item stacks the header above its text, and the muted variant fills
// the box.
func TestColumnItem(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Width(320).Padding(16).Children(func() {
			Item(c, Props{Variant: Muted, Group: Column}, func() {
				Header(c, func() {
					Media(c, func() {
						ui.Box(c).Size(24, 24).Radius(99).
							Background(theme.TokensOf(c).Border)
					})
					Content(c, func() {
						Title(c, "Pedro Duarte")
						Description(c, "@peduarte")
					})
				})
				Separator(c)
				Footer(c, func() {
					ui.Button(c, "Follow")
				})
			})
		})
	}, 400, 240)
	if !tt.HasText("Pedro Duarte") || !tt.HasText("Follow") {
		t.Fatal("the item's parts are not drawn")
	}
	head, _ := tt.Find("Pedro Duarte")
	button, _ := tt.Find("Follow")
	if button.Y <= head.Y {
		t.Errorf("the footer is at y=%v, not below the header at y=%v", button.Y, head.Y)
	}
	// The muted fill covers the box, so the page is not white beside the title.
	img := tt.Image()
	if p := img.RGBAAt(int(head.X-6), int(head.Y+head.H/2)); p.R > 250 {
		t.Error("the muted item is not filled")
	}
}
