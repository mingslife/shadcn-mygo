package theme

import (
	"math"

	"github.com/egoist/mygo/ui"
)

// OKLCH converts a CSS oklch(L C H) color to sRGB, so tokens keep the same
// source values as shadcn's CSS. L is 0..1, C is chroma, H is degrees.
func OKLCH(l, c, h float64) ui.Color {
	hr := h * math.Pi / 180
	a, b := c*math.Cos(hr), c*math.Sin(hr)

	l_ := l + 0.3963377774*a + 0.2158037573*b
	m_ := l - 0.1055613458*a - 0.0638541728*b
	s_ := l - 0.0894841775*a - 1.2914855480*b
	l_, m_, s_ = l_*l_*l_, m_*m_*m_, s_*s_*s_

	lin := [3]float64{
		4.0767416621*l_ - 3.3077115913*m_ + 0.2309699292*s_,
		-1.2684380046*l_ + 2.6097574011*m_ - 0.3413193965*s_,
		-0.0041960863*l_ - 0.7034186147*m_ + 1.7076147010*s_,
	}
	var out [3]uint8
	for i, v := range lin {
		v = max(0, min(1, v))
		if v <= 0.0031308 {
			v = 12.92 * v
		} else {
			v = 1.055*math.Pow(v, 1/2.4) - 0.055
		}
		out[i] = uint8(math.Round(v * 255))
	}
	return ui.RGB(out[0], out[1], out[2])
}
