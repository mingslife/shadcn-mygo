package messagescroller

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func harness(count *int) (*ui.Tester, *ui.ScrollState) {
	var s ui.ScrollState
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Padding(16).Children(func() {
			ui.Column(c).Width(300).Height(160).Children(func() {
				Scroller(c, &s, *count, func() {
					ui.Column(c).Gap(8).FillWidth().Padding(8).Children(func() {
						for i := 0; i < *count; i++ {
							ui.Text(c, "Message "+string(rune('A'+i))).FontSize(14)
						}
					})
				})
			})
		})
	}, 400, 260)
	return tt, &s
}

// Streaming can grow an existing row without changing the message count.
func TestStreamingExistingRow(t *testing.T) {
	stream := strings.Repeat("initial text ", 15)
	var s ui.ScrollState
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Width(240).Height(140).Children(func() {
			With(c, &s, Props{Count: 2, AutoScroll: true}, func() {
				ui.Column(c).FillWidth().Children(func() {
					Item(c, "old", false, func() {
						ui.Text(c, strings.Repeat("old content ", 30)).FillWidth()
					})
					Item(c, "stream", false, func() {
						ui.Text(c, stream).FillWidth()
					})
				})
			})
		})
	}, 400, 240)
	tt.Advance(time.Second)
	if s.MaxY <= 0 || s.Y < s.MaxY-1 {
		t.Fatalf("initial position: Y=%v max=%v", s.Y, s.MaxY)
	}
	stream += strings.Repeat("new tokens ", 25)
	tt.Frame()
	tt.Advance(time.Second)
	if s.Y < s.MaxY-1 {
		t.Fatalf("stream did not follow live edge: Y=%v max=%v", s.Y, s.MaxY)
	}
	for i := 0; i < 10; i++ {
		stream += strings.Repeat("chunk ", 8)
		tt.Frame()
		tt.Advance(40 * time.Millisecond)
	}
	tt.Advance(time.Second)
	if s.Y < s.MaxY-1 {
		t.Fatalf("repeated streaming lost live edge: Y=%v max=%v", s.Y, s.MaxY)
	}
	// Interrupt an in-flight follow, as when a reader scrolls up mid-stream.
	stream += strings.Repeat("next tokens ", 25)
	tt.Frame()
	s.Y = 0
	tt.Frame()
	stream += strings.Repeat("more tokens ", 25)
	tt.Frame()
	tt.Advance(time.Second)
	if s.Y > 1 {
		t.Fatalf("stream pulled a reader away from history: Y=%v", s.Y)
	}
}

// The feed opens at its foot and keeps it in view as messages arrive.
func TestSticksToFoot(t *testing.T) {
	count := 12
	tt, s := harness(&count)
	tt.Advance(400 * time.Millisecond)
	if s.Y < s.MaxY-1 {
		t.Fatalf("the feed did not open at the foot: Y=%v MaxY=%v", s.Y, s.MaxY)
	}
	count = 16
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	if s.Y < s.MaxY-1 {
		t.Fatalf("growth did not keep the foot: Y=%v MaxY=%v", s.Y, s.MaxY)
	}
}

// Scrolled up, the feed stays put as messages arrive, and the jump button
// brings the foot back.
func TestJumpButton(t *testing.T) {
	count := 12
	tt, s := harness(&count)
	tt.Advance(400 * time.Millisecond)
	s.Y = 0
	tt.Frame()
	if _, ok := tt.Find("Scroll to end"); !ok {
		t.Fatal("the jump button is not shown away from the foot")
	}
	count = 16
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	if s.Y > 1 {
		t.Fatalf("the reader was pulled down: Y=%v", s.Y)
	}
	if err := tt.Click("Scroll to end"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(800 * time.Millisecond)
	if s.Y < s.MaxY-1 {
		t.Fatalf("the jump did not reach the foot: Y=%v MaxY=%v", s.Y, s.MaxY)
	}
	if _, ok := tt.Find("Scroll to end"); ok {
		t.Error("the jump button stayed at the foot")
	}
}

func TestBottomFadeFollowsScrollPosition(t *testing.T) {
	for _, mode := range []struct {
		name string
		mask bool
	}{{"surface", false}, {"mask", true}} {
		t.Run(mode.name, func(t *testing.T) {
			var s ui.ScrollState
			blue := ui.RGB(0, 0, 255)
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Box(c).Fill().Background(blue).Children(func() {
					With(c, &s, Props{Default: Start, NoButton: true, FadeSurface: &blue, FadeMask: mode.mask}, func() {
						ui.Box(c).FillWidth().Height(600).Background(ui.RGB(255, 0, 0))
					})
				})
			}, 200, 200)
			tt.Advance(time.Second)
			tt.Frame()
			if s.MaxY < 96 {
				t.Fatalf("content is not scrollable: max=%v", s.MaxY)
			}
			fullFade := tt.Image().RGBAAt(50, 195)
			if fullFade.B < 100 || fullFade.R > 155 {
				t.Fatalf("bottom edge was not faded over the background: %v", fullFade)
			}
			s.Y = s.MaxY - 48
			tt.Frame()
			partialFade := tt.Image().RGBAAt(50, 195)
			if partialFade.R <= fullFade.R || partialFade.B >= fullFade.B {
				t.Fatalf("fade did not recede near the end: full=%v partial=%v", fullFade, partialFade)
			}
			s.Y = s.MaxY
			tt.Frame()
			atEnd := tt.Image().RGBAAt(50, 195)
			if atEnd.R < 245 || atEnd.B > 10 {
				t.Fatalf("bottom edge stayed faded at the end: %v", atEnd)
			}
		})
	}
}

func TestBottomFadeMaskPreservesNonuniformBackground(t *testing.T) {
	var s ui.ScrollState
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Children(func() {
			ui.Row(c).Absolute().Left(0).Right(0).Top(0).Bottom(0).Children(func() {
				ui.Box(c).Width(100).FillHeight().Background(ui.RGB(0, 0, 255))
				ui.Box(c).Width(100).FillHeight().Background(ui.RGB(0, 255, 0))
			})
			With(c, &s, Props{Default: Start, NoButton: true, FadeMask: true}, func() {
				ui.Box(c).FillWidth().Height(600).Background(ui.RGB(255, 0, 0))
			})
		})
	}, 200, 200)
	tt.Advance(time.Second)
	tt.Frame()
	left, right := tt.Image().RGBAAt(50, 195), tt.Image().RGBAAt(150, 195)
	if left.B < 100 || left.G > 10 || right.G < 100 || right.B > 10 {
		t.Fatalf("fade did not preserve the underlying colors: left=%v right=%v", left, right)
	}
}

// rows builds a transcript of n rows of the given ids, anchoring the ones in
// anchors, inside a 160 tall viewport.
func rows(ids []string, anchors map[string]bool, p Props, extra func()) (*ui.Tester, *ui.ScrollState) {
	var s ui.ScrollState
	p.Count = len(ids)
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Padding(16).Children(func() {
			ui.Column(c).Width(300).Height(160).Children(func() {
				With(c, &s, p, func() {
					ui.Column(c).Gap(8).FillWidth().Padding(8).Children(func() {
						for _, id := range ids {
							Item(c, id, anchors[id], func() {
								ui.Column(c).Gap(2).FillWidth().Children(func() {
									ui.Text(c, id).FontSize(14)
									ui.Text(c, "a line of reply text that wraps a little and keeps going for a while so each row is tall").FontSize(12)
								})
							})
						}
					})
				})
			})
			if extra != nil {
				extra()
			}
		})
	}, 400, 300)
	return tt, &s
}

// Start opens at the first row; LastAnchor opens at the last anchored turn.
func TestOpeningPositions(t *testing.T) {
	ids := []string{"u1", "a1", "u2", "a2", "u3", "a3"}
	anchors := map[string]bool{"u1": true, "u2": true, "u3": true}
	tt, s := rows(ids, anchors, Props{Default: Start}, nil)
	for i := 0; i < 4; i++ {
		tt.Frame()
	}
	if s.Y > 1 {
		t.Errorf("start opened at y=%v, want the top", s.Y)
	}
	tt2, s2 := rows(ids, anchors, Props{Default: LastAnchor}, nil)
	for i := 0; i < 4; i++ {
		tt2.Frame()
	}
	if s2.Y <= 1 || s2.Y >= s2.MaxY-1 {
		t.Errorf("last-anchor opened at y=%v (max %v), want the last turn", s2.Y, s2.MaxY)
	}
}

func TestStartDoesNotFollowToEndOnOpen(t *testing.T) {
	ids := []string{"u1", "a1", "u2", "a2", "u3", "a3", "a4", "a5"}
	for _, autoScroll := range []bool{false, true} {
		tt, s := rows(ids, nil, Props{Default: Start, AutoScroll: autoScroll}, nil)
		tt.Advance(2 * time.Second)
		if s.MaxY <= 1 || s.Y > 1 {
			t.Errorf("autoScroll=%v: opened at %v (max %v), want start", autoScroll, s.Y, s.MaxY)
		}
	}
}

func TestLastAnchorDoesNotFollowToEndOnOpen(t *testing.T) {
	ids := []string{"u1", "a1", "u2", "a2", "u3", "a3", "a4", "a5"}
	anchors := map[string]bool{"u1": true, "u2": true, "u3": true}
	for _, autoScroll := range []bool{false, true} {
		tt, s := rows(ids, anchors, Props{Default: LastAnchor, AutoScroll: autoScroll}, nil)
		tt.Advance(2 * time.Second)
		f := feeds[s]
		want := max(0, f.tops["u3"]-f.peek)
		if d := s.Y - want; d < -2 || d > 2 {
			t.Errorf("autoScroll=%v: opened at %v, want last anchor %v (max %v)", autoScroll, s.Y, want, s.MaxY)
		}
	}
}

func TestLastAnchorWithoutAnchorOpensAtEnd(t *testing.T) {
	ids := []string{"a1", "a2", "a3", "a4", "a5", "a6", "a7", "a8"}
	tt, s := rows(ids, nil, Props{Default: LastAnchor}, nil)
	tt.Advance(time.Second)
	if s.MaxY <= 1 || s.Y < s.MaxY-1 {
		t.Fatalf("opened at %v, want end %v", s.Y, s.MaxY)
	}
}

// Prepending history holds the row the reader was looking at: the view
// shifts by exactly the height added above it.
func TestPrependHoldsPlace(t *testing.T) {
	ids := []string{"m1", "m2", "m3", "m4", "m5", "m6", "m7", "m8", "m9", "m10"}
	var s ui.ScrollState
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Padding(16).Children(func() {
			ui.Column(c).Width(300).Height(160).Children(func() {
				With(c, &s, Props{Count: len(ids), PreserveOnPrepend: true, Default: Start}, func() {
					ui.Column(c).Gap(8).FillWidth().Padding(8).Children(func() {
						for _, id := range ids {
							Item(c, id, false, func() {
								ui.Column(c).Gap(2).FillWidth().Children(func() {
									ui.Text(c, id).FontSize(14)
									ui.Text(c, "a line of reply text that wraps a little and keeps going so the row is tall").FontSize(12)
								})
							})
						}
					})
				})
			})
		})
	}, 400, 300)
	for i := 0; i < 4; i++ {
		tt.Frame()
	}
	s.Y = 60
	tt.Frame()
	tt.Frame()
	f := feeds[&s]
	beforeTop, beforeY := f.tops["m1"], s.Y
	ids = append([]string{"h1", "h2", "h3"}, ids...)
	for i := 0; i < 6; i++ {
		tt.Frame()
	}
	added := f.tops["m1"] - beforeTop
	if d := (s.Y - beforeY) - added; d > 2 || d < -2 {
		t.Errorf("the view shifted %v but history added %v: the row moved %v DIPs", s.Y-beforeY, added, d)
	}
}

// ScrollToMessage brings the named row to the top; a missing id reports false.
func TestScrollToMessage(t *testing.T) {
	ids := []string{"m1", "m2", "m3", "m4", "m5", "m6", "m7", "m8", "m9", "m10", "m11", "m12"}
	tt, s := rows(ids, nil, Props{Default: Start}, nil)
	for i := 0; i < 4; i++ {
		tt.Frame()
	}
	if !ScrollToMessage(s, "m6") {
		t.Fatal("a mounted row was not found")
	}
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	f := feeds[s]
	if d := f.tops["m6"] - s.Y; d > 4 || d < -4 {
		t.Errorf("m6 sits %v from the viewport top, want it at the top", d)
	}
	if ScrollToMessage(s, "nope") {
		t.Error("a missing row reported found")
	}
}

func TestScrollToRemovedMessage(t *testing.T) {
	ids := []string{"a", "b", "c"}
	var s ui.ScrollState
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Width(240).Height(120).Children(func() {
			With(c, &s, Props{Count: len(ids)}, func() {
				ui.Column(c).FillWidth().Children(func() {
					for _, id := range ids {
						Item(c, id, false, func() { ui.Text(c, id).Height(60) })
					}
				})
			})
		})
	}, 400, 200)
	for range 4 {
		tt.Frame()
	}
	if !ScrollToMessage(&s, "b") {
		t.Fatal("mounted message not found")
	}
	ids = []string{"a", "c"}
	tt.Frame()
	if ScrollToMessage(&s, "b") {
		t.Fatal("removed message reported as mounted")
	}
}

func TestReleaseDiscardsMeasurements(t *testing.T) {
	tt, s := rows([]string{"a", "b", "c"}, nil, Props{}, nil)
	for range 4 {
		tt.Frame()
	}
	if _, ok := feeds[s]; !ok {
		t.Fatal("feed not initialized")
	}
	before := s.Y
	Release(s)
	if _, ok := feeds[s]; ok {
		t.Fatal("feed retained after release")
	}
	if s.Y != before || ScrollToMessage(s, "b") {
		t.Fatal("release changed the scroll state or retained a message")
	}
	Release(nil)
}

// Visible reports the rows on screen; CurrentAnchor the turn the reader is in.
func TestVisibility(t *testing.T) {
	ids := []string{"u1", "a1", "u2", "a2", "u3", "a3"}
	anchors := map[string]bool{"u1": true, "u2": true, "u3": true}
	tt, s := rows(ids, anchors, Props{Default: Start}, nil)
	for i := 0; i < 4; i++ {
		tt.Frame()
	}
	vis := Visible(s)
	if len(vis) == 0 || vis[0] != "u1" {
		t.Fatalf("visible=%v, want the first rows", vis)
	}
	if CurrentAnchor(s) != "u1" {
		t.Errorf("current anchor=%q, want u1", CurrentAnchor(s))
	}
	ScrollToEnd(s)
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	if CurrentAnchor(s) == "u1" {
		t.Error("the anchor did not advance after scrolling to the end")
	}
}

// An appended anchor moves near the top, keeping a peek of the row above it.
func TestAnchoringNewTurn(t *testing.T) {
	ids := []string{"u1", "a1", "u2", "a2", "u3", "a3", "u4", "a4"}
	anchors := map[string]bool{"u1": true, "u2": true, "u3": true, "u4": true, "u5": true}
	var s ui.ScrollState
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Padding(16).Children(func() {
			ui.Column(c).Width(300).Height(160).Children(func() {
				With(c, &s, Props{Count: len(ids), Default: End, Peek: 40}, func() {
					ui.Column(c).Gap(8).FillWidth().Padding(8).Children(func() {
						for _, id := range ids {
							Item(c, id, anchors[id], func() {
								ui.Column(c).Gap(2).FillWidth().Children(func() {
									ui.Text(c, id).FontSize(14)
									ui.Text(c, "a line of reply text that wraps a little and keeps going so the row is tall").FontSize(12)
								})
							})
						}
					})
				})
			})
		})
	}, 400, 300)
	for i := 0; i < 4; i++ {
		tt.Frame()
	}
	ids = append(ids, "u5", "a5", "a6")
	for i := 0; i < 3; i++ {
		tt.Frame()
	}
	tt.Advance(400 * time.Millisecond)
	f := feeds[&s]
	if d := f.tops["u5"] - s.Y; d < 30 || d > 50 {
		t.Errorf("the new turn sits %v from the top, want the 40 peek", d)
	}
}
