package item

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// A row item puts its title and description beside the media, with the actions
// at the far end, and an outlined item draws its border.
func TestRowItem(t *testing.T) {
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(420), s.Padding(16)).Children(func() {
			Item(Props{Variant: Outline, Group: Row, Title: "Security"}, func() {
				Media(func() {
					ui.Box().Style(s.Width(32), s.Height(32), s.Radius(6), s.Background(theme.TokensOf().Muted))
				})
				Content(func() {
					Title("Two-factor authentication")
					Description("Add a second step to your sign-in.")
				})
				Actions(func() {
					ui.Button("Enable")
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
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(320), s.Padding(16)).Children(func() {
			Item(Props{Variant: Muted, Group: Column}, func() {
				Header(func() {
					Media(func() {
						ui.Box().Style(s.Width(24), s.Height(24), s.Radius(99), s.Background(theme.TokensOf().Border))
					})
					Content(func() {
						Title("Pedro Duarte")
						Description("@peduarte")
					})
				})
				Separator()
				Footer(func() {
					ui.Button("Follow")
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
	var elems []ui.Element
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			Group(SizeDefault, func() {
				for _, title := range []string{"One", "Two"} {
					e := Item(Props{Variant: Outline}, func() {
						Content(func() { Title(title) })
					})
					elems = append(elems, e)
				}
			})
		})
	}, 400, 240)
	tt.Frame()
	b0, b1 := elems[0].LayoutBounds(), elems[1].LayoutBounds()
	gap := b1.Y - (b0.Y + b0.H)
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
		var elem ui.Element
		tt := ui.NewTester(func() {
			theme.Apply()
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
				Item(Props{Size: tc.size}, func() {
					elem = MediaWith(MediaProps{Variant: MediaImage}, func() {})
				})
			})
		}, 400, 240)
		tt.Frame()
		box := elem.LayoutBounds()
		if box.W != tc.want {
			t.Errorf("size %v: media box %v, want %v", tc.size, box.W, tc.want)
		}
	}
}

func TestImageMediaOffsetWithDescription(t *testing.T) {
	var item, media ui.Element
	tt := ui.NewTester(func() {
		theme.Apply()
		item = Item(Props{}, func() {
			media = MediaWith(MediaProps{Variant: MediaImage}, func() {})
			Content(func() {
				Title("Title")
				Description("Description")
			})
		})
	}, 400, 200)
	tt.Frame()
	if got := media.LayoutBounds().Y - item.LayoutBounds().Y; got != 13 {
		t.Errorf("image media top offset = %v, want 13", got)
	}
}

// XS drops the description to 12px and the content gap to zero.
func TestXSDescription(t *testing.T) {
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			Item(Props{Size: SizeXS}, func() {
				Content(func() {
					Title("Heading")
					Description("Small print")
				})
			})
		})
	}, 400, 240)
	tt.Frame()
	d, ok := tt.Find("Small print")
	if !ok {
		t.Fatal("description not drawn")
	}
	if d.H > 18 {
		t.Errorf("description height %v, want the 12px font", d.H)
	}
}

// With a description the media hangs at the top beside the title, not
// centered against both lines; without one it stays centered.
func TestMediaTopWithDescription(t *testing.T) {
	for _, withDesc := range []bool{true, false} {
		var media, title ui.Rect
		tt := ui.NewTester(func() {
			theme.Apply()
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
				Item(Props{Variant: Outline}, func() {
					m := MediaWith(MediaProps{Variant: MediaIcon}, func() {
						ui.Box().Style(s.Width(16), s.Height(16))
					})
					Content(func() {
						t := Title("Heading")
						media, title = m.LayoutBounds(), t.LayoutBounds()
						if withDesc {
							Description("Second line")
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
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			Item(Props{Variant: Outline}, func() {
				Content(func() {
					Title("Model")
					Description("Everyday tasks and UI generation.")
				})
			}).Style(s.Width(160))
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

func TestLinkOpensHref(t *testing.T) {
	tt := ui.NewTester(func() {
		theme.Apply()
		Item(Props{Href: "https://ui.shadcn.com", Title: "External resource"}, func() {
			Content(func() { Title("External resource") })
		})
	}, 400, 200)
	if err := tt.Click("External resource"); err != nil {
		t.Fatal(err)
	}
	urls := tt.OpenedURLs()
	if len(urls) != 1 || urls[0] != "https://ui.shadcn.com" {
		t.Fatalf("opened URLs = %v", urls)
	}
}
