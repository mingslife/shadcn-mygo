package theme

import (
	"testing"

	s "github.com/egoist/mygo/style"
)

func TestOKLCHExtremes(t *testing.T) {
	if got := OKLCH(1, 0, 0); got != s.RGB(255, 255, 255) {
		t.Errorf("oklch(1 0 0) = %+v, want white", got)
	}
	if got := OKLCH(0, 0, 0); got != s.RGB(0, 0, 0) {
		t.Errorf("oklch(0 0 0) = %+v, want black", got)
	}
}
