package terminal

import (
	"strconv"
	"strings"

	"github.com/gdamore/tcell/v2"
)

var ansi16Palette = [16][3]int32{
	{0, 0, 0},
	{128, 0, 0},
	{0, 128, 0},
	{128, 128, 0},
	{0, 0, 128},
	{128, 0, 128},
	{0, 128, 128},
	{192, 192, 192},
	{128, 128, 128},
	{255, 0, 0},
	{0, 255, 0},
	{255, 255, 0},
	{0, 0, 255},
	{255, 0, 255},
	{0, 255, 255},
	{255, 255, 255},
}

func clampByte(v int32) int32 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return v
}

func colorDistSq(r1, g1, b1, r2, g2, b2 int32) int64 {
	dr := int64(r1 - r2)
	dg := int64(g1 - g2)
	db := int64(b1 - b2)
	return dr*dr + dg*dg + db*db
}

func nearest16(r, g, b int32) tcell.Color {
	bestIdx := 0
	bestDist := int64(1 << 60)
	for i, p := range ansi16Palette {
		d := colorDistSq(r, g, b, p[0], p[1], p[2])
		if d < bestDist {
			bestDist = d
			bestIdx = i
		}
	}
	return tcell.PaletteColor(bestIdx)
}

func nearest256(r, g, b int32) tcell.Color {
	cubeSteps := [6]int32{0, 95, 135, 175, 215, 255}
	nearestCube := func(v int32) (int, int32) {
		bestI := 0
		bestD := int32(1 << 20)
		for i, c := range cubeSteps {
			d := v - c
			if d < 0 {
				d = -d
			}
			if d < bestD {
				bestD = d
				bestI = i
			}
		}
		return bestI, cubeSteps[bestI]
	}
	ri, cr := nearestCube(r)
	gi, cg := nearestCube(g)
	bi, cb := nearestCube(b)
	cubeIdx := 16 + 36*ri + 6*gi + bi
	bestDist := colorDistSq(r, g, b, cr, cg, cb)
	bestIdx := cubeIdx

	avg := (r + g + b) / 3
	grayI := int((avg - 8 + 5) / 10)
	if grayI < 0 {
		grayI = 0
	} else if grayI > 23 {
		grayI = 23
	}
	gv := int32(8 + 10*grayI)
	if colorDistSq(r, g, b, gv, gv, gv) < bestDist {
		bestIdx = 232 + grayI
	}
	return tcell.PaletteColor(bestIdx)
}

func isMonochrome(profile CapabilityProfile) bool {
	return profile.NoColor || (profile.Known && profile.Colors <= 2 && !profile.TrueColor)
}

func QuantizeRGB(r, g, b int32, profile CapabilityProfile) tcell.Color {
	r, g, b = clampByte(r), clampByte(g), clampByte(b)
	if isMonochrome(profile) {
		return tcell.ColorDefault
	}
	if profile.TrueColor {
		return tcell.NewRGBColor(r, g, b)
	}
	if profile.Known && profile.Colors >= 256 {
		return nearest256(r, g, b)
	}
	return nearest16(r, g, b)
}

func parseHexByte(s string) (int32, bool) {
	v, err := strconv.ParseInt(s, 16, 32)
	if err != nil {
		return 0, false
	}
	return int32(v), true
}

func parseColorSpecRGB(spec string) (int32, int32, int32, bool) {
	if strings.HasPrefix(spec, "#") {
		hex := spec[1:]
		if len(hex) == 3 {
			r, ok1 := parseHexByte(hex[0:1])
			g, ok2 := parseHexByte(hex[1:2])
			b, ok3 := parseHexByte(hex[2:3])
			if ok1 && ok2 && ok3 {
				return r * 17, g * 17, b * 17, true
			}
		}
		if len(hex) == 6 {
			r, ok1 := parseHexByte(hex[0:2])
			g, ok2 := parseHexByte(hex[2:4])
			b, ok3 := parseHexByte(hex[4:6])
			if ok1 && ok2 && ok3 {
				return r, g, b, true
			}
		}
		return 0, 0, 0, false
	}
	low := strings.ToLower(spec)
	if strings.HasPrefix(low, "rgb(") && strings.HasSuffix(low, ")") {
		inner := low[4 : len(low)-1]
		parts := strings.Split(inner, ",")
		if len(parts) == 3 {
			r, err1 := strconv.Atoi(strings.TrimSpace(parts[0]))
			g, err2 := strconv.Atoi(strings.TrimSpace(parts[1]))
			b, err3 := strconv.Atoi(strings.TrimSpace(parts[2]))
			if err1 == nil && err2 == nil && err3 == nil {
				return clampByte(int32(r)), clampByte(int32(g)), clampByte(int32(b)), true
			}
		}
	}
	return 0, 0, 0, false
}

func ValidColor(spec string) bool {
	return ResolveColor(spec, DefaultCapabilities()) != tcell.ColorDefault
}

func ResolveColor(spec string, profile CapabilityProfile) tcell.Color {
	spec = strings.TrimSpace(spec)
	if spec == "" {
		return tcell.ColorDefault
	}
	low := strings.ToLower(spec)
	if low == "default" || low == "reset" {
		return tcell.ColorReset
	}
	if isMonochrome(profile) {
		return tcell.ColorDefault
	}
	if r, g, b, ok := parseColorSpecRGB(spec); ok {
		return QuantizeRGB(r, g, b, profile)
	}
	if idx, err := strconv.Atoi(spec); err == nil && idx >= 0 && idx <= 255 {
		c := tcell.PaletteColor(idx)
		if profile.TrueColor || (profile.Known && profile.Colors >= 256) {
			return c
		}
		if idx < 16 {
			return c
		}
		r, g, b := c.RGB()
		if r >= 0 {
			return nearest16(r, g, b)
		}
		return c
	}
	c := tcell.GetColor(spec)
	if !c.Valid() {
		return tcell.ColorDefault
	}
	if !profile.TrueColor {
		if !profile.Known || profile.Colors < 256 || c.IsRGB() {
			if r, g, b := c.RGB(); r >= 0 {
				return QuantizeRGB(r, g, b, profile)
			}
		}
	}
	return c
}
