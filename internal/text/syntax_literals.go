package text

import "strings"

func (s syntaxSpec) quotedSize(input string) int {
	q := input[0]
	opening := 1
	if s.tripleQuotes && len(input) >= 3 && input[1] == q && input[2] == q {
		opening = 3
	}
	multiline := q == '`' || opening == 3 || s.multiline
	raw := q == '`' && s.rawBacktick || q == '\'' && s.rawSingle
	for i := opening; i < len(input); i++ {
		switch input[i] {
		case '\n':
			if !multiline {
				return i
			}
		case '\\':
			if !raw && i+1 < len(input) {
				i++
			}
		case q:
			if opening == 3 && (len(input)-i < 3 || input[i+1] != q || input[i+2] != q) {
				continue
			}
			if s.doubledQuote && i+1 < len(input) && input[i+1] == q {
				i++
				continue
			}
			return i + opening
		}
	}
	return len(input)
}

func luaBracketSize(input string) int {
	if len(input) < 2 || input[0] != '[' {
		return 0
	}
	open := 1
	for open < len(input) && input[open] == '=' {
		open++
	}
	if open == len(input) || input[open] != '[' {
		return 0
	}
	for i := open + 1; i < len(input); i++ {
		if input[i] != ']' {
			continue
		}
		j := i + 1
		for j < len(input) && input[j] == '=' {
			j++
		}
		if j < len(input) && input[j] == ']' && j-i == open {
			return j + 1
		}
		i = j - 1
	}
	return len(input)
}

func yamlScalarSize(source string, start int) int {
	tail := source[start:]
	i := 1
	for i < len(tail) && i <= 2 && (tail[i] == '+' || tail[i] == '-' || asciiDigit(tail[i])) {
		i++
	}
	rest := strings.TrimLeft(tail[i:], " \t")
	if rest == "" || rest[0] != '#' && rest[0] != '\n' && rest[0] != '\r' {
		return 0
	}
	previous := strings.TrimRight(source[:start], " \t")
	if previous == "" || previous[len(previous)-1] != ':' && previous[len(previous)-1] != '-' {
		return 0
	}
	line := source[strings.LastIndexByte(source[:start], '\n')+1 : start]
	indent := len(line) - len(strings.TrimLeft(line, " "))
	end := syntaxLineEnd(tail)
	for end < len(tail) {
		line := tail[end+1:]
		size := syntaxLineEnd(line)
		plain := strings.TrimLeft(line[:size], " ")
		if plain != "" && plain != "\r" && size-len(plain) <= indent {
			break
		}
		end += size + 1
	}
	return end
}

func asciiDigit(b byte) bool { return b >= '0' && b <= '9' }

func syntaxNumberSize(input string) int {
	i := 0
	if input[0] == '-' || input[0] == '+' {
		i++
	}
	if i >= len(input) || !asciiDigit(input[i]) && (input[i] != '.' || i+1 >= len(input) || !asciiDigit(input[i+1])) {
		return 0
	}
	base := byte(10)
	if i+2 < len(input) && input[i] == '0' {
		switch input[i+1] | 0x20 {
		case 'x':
			base = 16
		case 'o':
			base = 8
		case 'b':
			base = 2
		}
		if base != 10 {
			i += 2
		}
	}
	i += syntaxDigits(input[i:], base)
	if (base == 10 || base == 16) && i < len(input) && input[i] == '.' &&
		(i+1 == len(input) || input[i+1] != '.') {
		i += 1 + syntaxDigits(input[i+1:], base)
	}
	if i == len(input) {
		return i
	}
	exp := input[i] | 0x20
	if base == 10 && exp != 'e' || base == 16 && exp != 'p' || base != 10 && base != 16 {
		return i
	}
	j := i + 1
	if j < len(input) && (input[j] == '+' || input[j] == '-') {
		j++
	}
	if j < len(input) && asciiDigit(input[j]) {
		return j + syntaxDigits(input[j:], 10)
	}
	return i
}

func syntaxDigits(input string, base byte) int {
	for i := 0; i < len(input); i++ {
		b := input[i]
		if b == '_' || b >= '0' && b < '0'+min(base, 10) {
			continue
		}
		b |= 0x20
		if base != 16 || b < 'a' || b > 'f' {
			return i
		}
	}
	return len(input)
}
