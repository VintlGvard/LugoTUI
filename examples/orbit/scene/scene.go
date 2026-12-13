package scene

import (
	"fmt"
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
	dusk  = ink(0x907aea)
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

func Signal(c Surface, draft string) {
	w, h := c.Width(), c.Height()
	if h < 1 || w < 3 {
		return
	}
	if draft == "" {
		c.Print(0, h/2, "Type a note to see its UTF-8 bytes", iris)
		return
	}
	data := draft[max(0, len(draft)-w/3):]
	x := (w - len(data)*3) / 2
	for i := 0; i < len(data); i++ {
		value := data[i]
		style := iris
		if value >= 128 {
			style = peach
		}
		for row := range h - 1 {
			mask := byte(1 << (row * 8 / (h - 1)))
			if value&mask == 0 {
				c.Print(x, h-2-row, "░░", dusk)
			} else {
				c.Print(x, h-2-row, "██", style)
			}
		}
		c.Print(x, h-1, fmt.Sprintf("%02X", value), cream)
		x += 3
	}
}
