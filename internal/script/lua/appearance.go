package lua

import (
	"fmt"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	glua "github.com/yuin/gopher-lua"
)

func loadAppearance(spec *glua.LTable) (core.Theme, map[string]core.Style, error) {
	var budget Budget
	theme, err := readTheme(spec.RawGetString("theme"), &budget)
	if err != nil {
		return core.Theme{}, nil, err
	}
	definitions, err := appearanceMap(spec.RawGetString("styles"), "styles", &budget)
	if err != nil {
		return core.Theme{}, nil, err
	}
	if len(definitions) == 0 {
		return theme, nil, nil
	}
	styles := make(map[string]core.Style, len(definitions))
	for name, value := range definitions {
		props, ok := value.(map[string]any)
		if name == "" || len(name) > core.MaxIDBytes || !ok {
			return core.Theme{}, nil, fmt.Errorf("styles[%q]: expected a style table and a non-empty name of at most 128 bytes", name)
		}
		style, err := core.StyleFromMap(props)
		if err != nil {
			return core.Theme{}, nil, fmt.Errorf("styles[%q]: %w", name, err)
		}
		for _, colorKey := range []string{"fg", "bg", "underline_color"} {
			if color, _ := props[colorKey].(string); color != "" && !terminal.ValidColor(color) {
				return core.Theme{}, nil, fmt.Errorf("styles[%q].%s: invalid color %q", name, colorKey, color)
			}
		}
		styles[name] = style
	}
	return theme, styles, nil
}

func readTheme(value glua.LValue, budget *Budget) (core.Theme, error) {
	values, err := appearanceMap(value, "theme", budget)
	if err != nil {
		return core.Theme{}, err
	}
	return core.ThemeFromMap(values, terminal.ValidColor)
}

func appearanceMap(value glua.LValue, name string, budget *Budget) (map[string]any, error) {
	if value == glua.LNil {
		return nil, nil
	}
	plain, err := LuaPlainBudget(value, 0, budget)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	props, ok := plain.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("%s must be a table with string keys", name)
	}
	return props, nil
}

func ResolveStyleName(props map[string]any, styles map[string]core.Style) error {
	name, named := props["style"].(string)
	if !named {
		return nil
	}
	style, ok := styles[name]
	if !ok {
		return fmt.Errorf("unknown style %q", name)
	}
	props["style"] = style
	return nil
}
