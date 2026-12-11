package render

import "github.com/VintlGvard/LugoTUI/internal/core"

func (cb *CellBuffer) Outline(rect core.Rect, strong bool) {
	visible := rect.Intersect(core.Rect{W: cb.w, H: cb.h})
	if visible.W <= 0 || visible.H <= 0 {
		return
	}
	for y := visible.Y; y < visible.Y+visible.H; y++ {
		if y == rect.Y || y == rect.Y+rect.H-1 {
			for x := visible.X; x < visible.X+visible.W; x++ {
				cb.outlineCell(x, y, strong)
			}
			continue
		}
		if visible.X == rect.X {
			cb.outlineCell(visible.X, y, strong)
		}
		if right := rect.X + rect.W - 1; right >= visible.X && right < visible.X+visible.W {
			cb.outlineCell(right, y, strong)
		}
	}
}

func (cb *CellBuffer) outlineCell(x, y int, strong bool) {
	markRow(cb.rowTouched, y)
	idx := y*cb.w + x
	if cb.back[idx].continuation && x > 0 {
		idx--
		x--
	}
	cell := &cb.back[idx]
	if strong {
		cell.style = cell.style.Reverse(true).Bold(true)
	} else {
		cell.style = cell.style.Underline(true)
	}
	if cell.width > 1 && x+1 < cb.w && cb.back[idx+1].continuation {
		cb.back[idx+1].style = cell.style
	}
}
