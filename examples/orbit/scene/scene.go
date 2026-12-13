package scene

import (
	"math"

	"github.com/gdamore/tcell/v2"
)

type Surface interface {
	Width() int
	Height() int
	SetCell(x, y int, r rune, st ...tcell.Style)
	Print(x, y int, text string, st ...tcell.Style)
}

func ink(hex int32) tcell.Style {
	return tcell.StyleDefault.Foreground(tcell.NewHexColor(hex))
}

var (
	cream = ink(0xffecc4)
	peach = ink(0xffab77)
	coral = ink(0xff7357)
	iris  = ink(0xb7a5ff)
	dusk  = ink(0x7964d9)
)

func Planet(c Surface) {
	w, h := c.Width(), c.Height()
	radius := math.Min(float64(h)*.47, float64(w)*.145)
	for y := range h {
		for x := range w {
			u := (float64(x) + .5 - float64(w)/2) * .6 / radius
			v := (float64(y) + .5 - float64(h)/2) / radius
			noise := math.Mod(math.Abs(math.Sin(u*142+v*173)*3187), 1)
			ch, style := pixel(u, v, noise)
			if ch != ' ' {
				c.SetCell(x, y, ch, style)
			}
		}
	}
}

func pixel(x, y, noise float64) (rune, tcell.Style) {
	r := math.Hypot(x, y)
	tilt := y + x*.31
	ring := math.Hypot(x-y*.31, tilt*5)
	if (r > 1 || tilt > 0) && ring > 1.3 && ring < 2.45 {
		switch {
		case ring < 1.55:
			return '░', iris
		case ring < 1.91:
			return '▓', cream
		case ring < 2.08:
			return '=', peach
		case ring > 2.23:
			return '▒', iris
		}
	}
	if r > 1 {
		if noise > .993 {
			return '+', cream
		}
		if noise < .055 {
			return '.', iris
		}
		return ' ', dusk
	}
	z := math.Sqrt(1 - r*r)
	band := tilt - .17*z
	light := .62*z - .66*x - .5*y + noise*.2 + .09*math.Sin(band*22)
	switch {
	case light < -.2:
		return '░', dusk
	case light < .04:
		return '▒', dusk
	case light < .22:
		return '▓', iris
	case light < .42 || band > .38:
		return '█', coral
	case light > .97 && math.Sin(band*19) > .3:
		return '▓', cream
	case math.Sin(band*15) > .5:
		return '▓', peach
	default:
		return '█', peach
	}
}

func Signal(c Surface) {
	w, h := c.Width(), c.Height()
	for x := range w {
		f := float64(x)/float64(w) - .5
		power := .08 + .7*math.Exp(-280*f*f) + .32*math.Exp(-500*math.Pow(math.Abs(f)-.21, 2))
		n := int((power + .07*math.Sin(f*157)) * float64(h-2))
		for i := range n {
			style := iris
			if i > h/4 {
				style = peach
			}
			c.SetCell(x, h-3-i, '▓', style)
		}
	}
	c.Print(0, h-2, "8400 MHz", cream)
	c.Print(w-8, h-2, "8410 MHz", cream)
}
