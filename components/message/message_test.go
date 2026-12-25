package message

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// The row puts the avatar before the content at Start and after it at End.
func TestAvatarSide(t *testing.T) {
	for _, a := range []Align{Start, End} {
		a := a
		tt := ui.NewTester(func() {
			theme.Apply()
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
				Group(func() {
					Message(a,
						func() { Avatar("PD") },
						func() {
							Content(a, func() {
								Header("Pedro")
								ui.Text("Hi!").Style(s.FontSize(14))
								Footer("Seen")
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

func TestEndHeaderStaysAtStart(t *testing.T) {
	tt := ui.NewTester(func() {
		theme.Apply()
		Message(End, nil, func() {
			Content(End, func() {
				Header("Sender")
				ui.Text("Body")
				Footer("Read")
			})
		})
	}, 400, 200)
	header, ok := tt.Find("Sender")
	if !ok {
		t.Fatal("header not found")
	}
	footer, ok := tt.Find("Read")
	if !ok {
		t.Fatal("footer not found")
	}
	if header.X >= footer.X {
		t.Fatalf("header x=%v should precede end-aligned footer x=%v", header.X, footer.X)
	}
}
