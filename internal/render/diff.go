package render

import "github.com/gdamore/tcell/v2"

type DiffCell struct {
	mainc        rune
	comb         string
	width        int
	continuation bool
	style        tcell.Style
}
