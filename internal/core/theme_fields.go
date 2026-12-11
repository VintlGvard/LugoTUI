package core

import (
	"fmt"
	"reflect"
	"strings"
	"unicode"
)

var themeFields = func() map[string]int {
	typ := reflect.TypeFor[Theme]()
	fields := make(map[string]int, typ.NumField())
	for i := range typ.NumField() {
		var name strings.Builder
		for offset, ch := range typ.Field(i).Name {
			if offset != 0 && unicode.IsUpper(ch) {
				name.WriteByte('_')
			}
			name.WriteRune(unicode.ToLower(ch))
		}
		fields[name.String()] = i
	}
	return fields
}()

func ThemeFields() map[string]string {
	fields := make(map[string]string, len(themeFields))
	typ := reflect.TypeFor[Theme]()
	for name, index := range themeFields {
		fields[name] = typ.Field(index).Type.Kind().String()
	}
	return fields
}

func ThemeFromMap(values map[string]any, validColor func(string) bool) (Theme, error) {
	var theme Theme
	dst := reflect.ValueOf(&theme).Elem()
	for name, value := range values {
		index, ok := themeFields[name]
		if !ok {
			return Theme{}, fmt.Errorf("unknown theme token %q", name)
		}
		switch field := dst.Field(index); field.Kind() {
		case reflect.String:
			color, ok := value.(string)
			if !ok || (color != "" && !validColor(color)) {
				return Theme{}, fmt.Errorf("theme.%s must be a valid color string", name)
			}
			field.SetString(color)
		case reflect.Float64:
			alpha, ok := value.(float64)
			if !ok || !Finite(alpha) || alpha < 0 || alpha > 1 {
				return Theme{}, fmt.Errorf("theme.%s must be a number in [0, 1]", name)
			}
			field.SetFloat(alpha)
		}
	}
	return theme, nil
}

func (t Theme) Overlay(base Theme) Theme {
	if t == (Theme{}) {
		return base
	}
	fields, dst := reflect.ValueOf(t), reflect.ValueOf(&base).Elem()
	for i := range fields.NumField() {
		if field := fields.Field(i); !field.IsZero() {
			dst.Field(i).Set(field)
		}
	}
	return base
}
