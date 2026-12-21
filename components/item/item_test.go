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

// Group stacks items with the size's gap.
func TestGroupGap(t *testing.T) {
	var boxes []ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		boxes = boxes[:0]
		ui.Column(c).Fill().Padding(16).Children(func() {
			Group(c, SizeDefault, func() {
				for _, title := range []string{"One", "Two"} {
					e := Item(c, Props{Variant: Outline}, func() {
						Content(c, func() { Title(c, title) })
					})
					boxes = append(boxes, e.LayoutBounds())
				}
			})
		})
	}, 400, 240)
	tt.Frame()
	tt.Frame()
	gap := boxes[1].Y - (boxes[0].Y + boxes[0].H)
	if gap < 15 || gap > 17 {
		t.Errorf("gap between boxes = %v, want 16", gap)
	}
}

// The image mediasquare follows the item's size: 40 default, 24 for XS.
func TestMediaImageSize(t *testing.T) {
	for _, tc := range []struct {
		size Size
		want float32
	}{{SizeDefault, 40}, {SizeSM, 32}, {SizeXS, 24}} {
		var box ui.Rect
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Apply(c)
			ui.Column(c).Fill().Padding(16).Children(func() {
				Item(c, Props{Size: tc.size}, func() {
					e := MediaWith(c, MediaProps{Variant: MediaImage}, func() {})
					box = e.LayoutBounds()
				})
			})
		}, 400, 240)
		tt.Frame()
		tt.Frame()
		if box.W != tc.want {
			t.Errorf("size %v: media box %v, want %v", tc.size, box.W, tc.want)
		}
	}
}

// XS drops the description to 12px and the content gap to zero.
func TestXSDescription(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Padding(16).Children(func() {
			Item(c, Props{Size: SizeXS}, func() {
				Content(c, func() {
					Title(c, "Heading")
					Description(c, "Small print")
				})
			})
		})
	}, 400, 240)
	tt.Frame()
	d, ok := tt.Find("Small print")
	if !ok {
		t.Fatal("description not drawn")
	}
	if d.H > 16 {
		t.Errorf("description height %v, want the 12px font", d.H)
	}
}

// With a description the media hangs at the top beside the title, not
// centered against both lines; without one it stays centered.
func TestMediaTopWithDescription(t *testing.T) {
	for _, withDesc := range []bool{true, false} {
		var media, title ui.Rect
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Apply(c)
			ui.Column(c).Fill().Padding(16).Children(func() {
				Item(c, Props{Variant: Outline}, func() {
					m := MediaWith(c, MediaProps{Variant: MediaIcon}, func() {
						ui.Box(c).Size(16, 16)
					})
					Content(c, func() {
						t := Title(c, "Heading")
						media, title = m.LayoutBounds(), t.LayoutBounds()
						if withDesc {
							Description(c, "Second line")
						}
					})
				})
			})
		}, 400, 240)
		for i := 0; i < 3; i++ {
			tt.Frame()
		}
		if withDesc {
			if media.Y > title.Y+4 {
				t.Errorf("media at y=%v, want it level with the title at y=%v", media.Y, title.Y)
			}
		} else if media.Y < title.Y {
			t.Errorf("media at y=%v above the title at y=%v, want centered", media.Y, title.Y)
		}
	}
}

// A long description wraps to a second line instead of truncating, as
// line-clamp-2.
func TestDescriptionWraps(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Padding(16).Children(func() {
			Item(c, Props{Variant: Outline}, func() {
				Content(c, func() {
					Title(c, "Model")
					Description(c, "Everyday tasks and UI generation.")
				})
			}).Width(160)
		})
	}, 400, 240)
	tt.Frame()
	d, ok := tt.Find("Everyday tasks and UI generation.")
	if !ok {
		t.Fatal("description not drawn")
	}
	if d.H < 30 {
		t.Errorf("description height %v, want two wrapped lines", d.H)
	}
}
