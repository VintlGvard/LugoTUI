package text

import (
	"strconv"
	"strings"

	"github.com/yuin/goldmark/util"
)

func markdownLiteral(input []byte, raw bool) string {
	s := string(input)
	if !raw {
		s = markdownDecode(s)
	}
	return markdownPlain(s)
}

func markdownDecode(s string) string {
	index := strings.IndexAny(s, "\\&")
	if index < 0 {
		return s
	}
	var b strings.Builder
	b.WriteString(s[:index])
	for i := index; i < len(s); {
		if s[i] == '\\' && i+1 < len(s) && util.IsPunct(s[i+1]) {
			b.WriteByte(s[i+1])
			i += 2
			continue
		}
		if s[i] == '&' {
			if end := strings.IndexByte(s[i+1:min(i+34, len(s))], ';'); end >= 0 {
				if value, ok := markdownEntity(s[i+1 : i+1+end]); ok {
					b.WriteString(value)
					i += end + 2
					continue
				}
			}
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}

func markdownEntity(name string) (string, bool) {
	if number, numeric := strings.CutPrefix(name, "#"); numeric {
		base, digits := 10, 7
		if len(number) != 0 && (number[0] == 'x' || number[0] == 'X') {
			base, digits, number = 16, 6, number[1:]
		}
		if len(number) == 0 || len(number) > digits || number[0] == '+' {
			return "", false
		}
		value, err := strconv.ParseUint(number, base, 32)
		if err != nil {
			return "", false
		}
		return string(util.ToValidRune(rune(value))), true
	}
	if entity, ok := util.LookUpHTML5EntityByName(name); ok {
		return string(entity.Characters), true
	}
	return "", false
}
