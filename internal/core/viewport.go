package core

func ViewportBreakpoint(width int) string {
	switch {
	case width >= 120:
		return "xl"
	case width >= 80:
		return "lg"
	case width >= 60:
		return "md"
	case width >= 40:
		return "sm"
	default:
		return "xs"
	}
}
