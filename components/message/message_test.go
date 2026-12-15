package message

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// The row puts the avatar before the content at Start and after it at End.
func TestAvatarSide(t *testing.T) {
	for _, a := range []Align{Start, End} {
		a := a
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Apply(c)
			ui.Column(c).Fill().Padding(16).Children(func() {
				Group(c, func() {
					Message(c, a,
						func() { Avatar(c, "PD") },
						func() {
							Content(c, a, func() {
								Header(c, "Pedro")
								ui.Text(c, "Hi!").FontSize(14)
								Footer(c, "Seen")
							})
						})
				})
			})
		}, 480, 200)
		av, ok := tt.Find("PD")
		if !ok {
			t.Fatal("the avatar is not drawn")
		}
		body, _ := tt.Find("Hi!")
		if a == Start && av.X >= body.X {
			t.Errorf("Start: avatar x=%v not left of the body %v", av.X, body.X)
		}
		if a == End && av.X <= body.X {
			t.Errorf("End: avatar x=%v not right of the body %v", av.X, body.X)
		}
		for _, want := range []string{"Pedro", "Seen"} {
			if !tt.HasText(want) {
				t.Errorf("%q is not drawn", want)
			}
		}
	}
}
