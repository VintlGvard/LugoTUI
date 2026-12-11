package text

import "strings"

const jsKeywords = "as async await break case catch class const continue debugger default delete do else export extends false finally for from function get if import in instanceof let new null of return set static super switch this throw true try typeof undefined var void while with yield"

var syntaxSpecs = [...]syntaxSpec{
	syntaxGo: {
		words: syntaxWords(
			"break case chan const continue default defer else fallthrough for func go goto if import interface map package range return select struct switch type var true false nil iota",
			"any bool byte comparable complex64 complex128 error float32 float64 int int8 int16 int32 int64 rune string uint uint8 uint16 uint32 uint64 uintptr", ""),
		lineComment: "//", blockComment: true, singleQuote: true, backticks: true, rawBacktick: true, functions: true,
	},
	syntaxLua: {
		words: syntaxWords(
			"and break do else elseif end false for function goto if in local nil not or repeat return then true until while", "", ""),
		lineComment: "--", luaBrackets: true, singleQuote: true, functions: true,
	},
	syntaxJSON: {words: syntaxWords("true false null", "", "")},
	syntaxYAML: {
		words:       syntaxWords("true false null yes no on off", "", ""),
		lineComment: "#", singleQuote: true, doubledQuote: true, multiline: true, foldWords: true, yamlScalars: true,
	},
	syntaxBash: {
		words: syntaxWords(
			"if then else elif fi for while until do done case esac in select function time coproc local return export unset declare readonly true false",
			"", "echo printf read cd test source set trap exec exit shift alias type command mapfile"),
		lineComment: "#", singleQuote: true, rawSingle: true, multiline: true, backticks: true, functions: true,
	},
	syntaxPython: {
		words: syntaxWords(
			"and as assert async await break case class continue def del elif else except False finally for from global if import in is lambda match None nonlocal not or pass raise return True try while with yield",
			"bool bytes complex dict float int list object set str tuple type", ""),
		lineComment: "#", singleQuote: true, tripleQuotes: true, functions: true,
	},
	syntaxJS: {
		words:       syntaxWords(jsKeywords, "", ""),
		lineComment: "//", blockComment: true, singleQuote: true, backticks: true, functions: true,
	},
	syntaxTS: {
		words: syntaxWords(jsKeywords+" abstract accessor asserts declare enum implements infer interface is keyof module namespace override private protected public readonly satisfies type unique using",
			"any bigint boolean never number object string symbol unknown", ""),
		lineComment: "//", blockComment: true, singleQuote: true, backticks: true, functions: true,
	},
	syntaxSQL: {
		words: syntaxWords(
			"add all alter and as asc begin between by case check column commit constraint create cross database default delete desc distinct drop else end except exists false foreign from full grant group having in index inner insert into is join key left like limit not null offset on or order outer primary references returning revoke right rollback select set table then transaction true truncate union unique update using values view when where window with",
			"bigint boolean char date decimal double float int integer interval json numeric real smallint text time timestamp varchar", ""),
		lineComment: "--", blockComment: true, singleQuote: true, backticks: true, doubledQuote: true, rawSingle: true, multiline: true, functions: true, foldWords: true,
	},
}

func syntaxWords(keywords, types, functions string) map[string]SyntaxKind {
	words := make(map[string]SyntaxKind)
	for _, category := range [...]struct {
		list string
		kind SyntaxKind
	}{{keywords, SyntaxKeyword}, {types, SyntaxType}, {functions, SyntaxFunction}} {
		for word := range strings.FieldsSeq(category.list) {
			words[word] = category.kind
		}
	}
	return words
}
