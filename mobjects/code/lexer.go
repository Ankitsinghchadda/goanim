// Package code provides syntax-highlighted CodeBlock, Magic-Move Diff,
// token-anchored coordinates, and animated TerminalBlock mobjects for teaching code.
package code

import (
	"image/color"
	"strings"
	"unicode"
)

// Language selects syntax highlighting rules for CodeBlock.
type Language uint8

const (
	LangPlain Language = iota
	LangGo
	LangPython
	LangLua
	LangJS
	LangSQL
	LangJSON
	LangHTTP
	LangBash
	// LangPseudo highlights plain-English server pseudocode: request
	// verbs, control words, and common system-design nouns.
	LangPseudo
)

// TokenKind classifies syntax tokens in a line of code.
type TokenKind uint8

const (
	TokPlain TokenKind = iota
	TokKeyword
	TokType
	TokString
	TokNumber
	TokComment
	TokFunc
	TokOperator
	TokPunct
)

// Token is a single syntax-highlighted slice of a line.
type Token struct {
	Kind TokenKind
	Text string
}

// Theme defines card chrome and token colors for CodeBlock.
type Theme struct {
	Name          string
	Flat          bool        // plain panel, mono title tab; no shadow, glow or traffic lights
	FocusBar      color.Color // accent beside focused lines; nil = cyan
	Background    color.Color
	ChromeBg      color.Color
	Border        color.Color
	LineNumColor  color.Color
	FocusLineBg   color.Color
	AddedLineBg   color.Color
	RemovedLineBg color.Color
	TitleColor    color.Color
	Colors        map[TokenKind]color.Color
}

// ThemeDark is a high-contrast slate theme tuned for 1080p/mobile video clarity.
var ThemeDark = Theme{
	Name:          "Dark",
	Background:    color.RGBA{0x0F, 0x17, 0x2A, 0xFF},
	ChromeBg:      color.RGBA{0x1E, 0x29, 0x3B, 0xFF},
	Border:        color.RGBA{0x33, 0x41, 0x55, 0xFF},
	LineNumColor:  color.RGBA{0x64, 0x74, 0x8B, 0xFF},
	FocusLineBg:   color.RGBA{0x1E, 0x3A, 0x5F, 0xFF},
	AddedLineBg:   color.NRGBA{0x06, 0x4E, 0x3B, 0xCC},
	RemovedLineBg: color.NRGBA{0x7F, 0x1D, 0x1D, 0xCC},
	TitleColor:    color.RGBA{0xCB, 0xD5, 0xE1, 0xFF},
	Colors: map[TokenKind]color.Color{
		TokPlain:    color.RGBA{0xE2, 0xE8, 0xF0, 0xFF},
		TokKeyword:  color.RGBA{0xF4, 0x72, 0xB6, 0xFF},
		TokType:     color.RGBA{0x38, 0xBD, 0xF8, 0xFF},
		TokString:   color.RGBA{0x4A, 0xDE, 0x80, 0xFF},
		TokNumber:   color.RGBA{0xFB, 0x92, 0x3C, 0xFF},
		TokComment:  color.RGBA{0x94, 0xA3, 0xB8, 0xFF},
		TokFunc:     color.RGBA{0xFA, 0xCC, 0x15, 0xFF},
		TokOperator: color.RGBA{0x22, 0xD3, 0xEE, 0xFF},
		TokPunct:    color.RGBA{0x94, 0xA3, 0xB8, 0xFF},
	},
}

// ThemeLight is a clean paper-friendly light theme.
var ThemeLight = Theme{
	Name:          "Light",
	Background:    color.RGBA{0xFF, 0xFF, 0xFF, 0xFF},
	ChromeBg:      color.RGBA{0xF1, 0xF5, 0xF9, 0xFF},
	Border:        color.RGBA{0xCB, 0xD5, 0xE1, 0xFF},
	LineNumColor:  color.RGBA{0x94, 0xA3, 0xB8, 0xFF},
	FocusLineBg:   color.RGBA{0xE0, 0xF2, 0xFE, 0xFF},
	AddedLineBg:   color.NRGBA{0xDC, 0xFC, 0xE7, 0xEE},
	RemovedLineBg: color.NRGBA{0xFE, 0xE2, 0xE2, 0xEE},
	TitleColor:    color.RGBA{0x33, 0x41, 0x55, 0xFF},
	Colors: map[TokenKind]color.Color{
		TokPlain:    color.RGBA{0x0F, 0x17, 0x2A, 0xFF},
		TokKeyword:  color.RGBA{0xBE, 0x18, 0x5D, 0xFF},
		TokType:     color.RGBA{0x03, 0x69, 0xA1, 0xFF},
		TokString:   color.RGBA{0x15, 0x80, 0x3D, 0xFF},
		TokNumber:   color.RGBA{0xC2, 0x41, 0x0C, 0xFF},
		TokComment:  color.RGBA{0x64, 0x74, 0x8B, 0xFF},
		TokFunc:     color.RGBA{0x6D, 0x28, 0xD9, 0xFF},
		TokOperator: color.RGBA{0x0E, 0x74, 0x90, 0xFF},
		TokPunct:    color.RGBA{0x47, 0x55, 0x69, 0xFF},
	},
}

var langKeywords = map[Language]map[string]bool{
	LangGo:     toSet("func", "return", "if", "else", "for", "range", "switch", "case", "default", "break", "continue", "go", "defer", "select", "var", "const", "type", "struct", "interface", "package", "import", "map", "chan", "true", "false", "nil"),
	LangPython: toSet("def", "return", "if", "elif", "else", "for", "while", "in", "not", "and", "or", "import", "from", "as", "class", "with", "try", "except", "finally", "raise", "pass", "yield", "async", "await", "True", "False", "None"),
	LangLua:    toSet("local", "function", "end", "if", "then", "else", "elseif", "for", "while", "do", "repeat", "until", "return", "and", "or", "not", "in", "true", "false", "nil"),
	LangJS:     toSet("function", "const", "let", "var", "return", "if", "else", "for", "while", "switch", "case", "break", "await", "async", "class", "new", "import", "export", "from", "try", "catch", "throw", "true", "false", "null", "undefined"),
	LangSQL:    toSet("SELECT", "FROM", "WHERE", "INSERT", "INTO", "VALUES", "UPDATE", "SET", "DELETE", "JOIN", "LEFT", "INNER", "ON", "GROUP", "BY", "ORDER", "LIMIT", "AS", "AND", "OR", "NOT", "IN", "BEGIN", "COMMIT", "ROLLBACK", "COUNT", "select", "from", "where", "insert", "into", "values", "update", "set", "delete", "join", "on", "group", "by", "order", "limit", "as", "and", "or", "begin", "commit"),
	LangHTTP:   toSet("GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS", "HTTP/1.1", "HTTP/2", "OK", "Too", "Many", "Requests", "Service", "Unavailable"),
	LangBash:   toSet("if", "then", "else", "fi", "for", "do", "done", "export", "curl", "redis-cli", "go", "echo", "set", "exit"),
	LangJSON:   toSet("true", "false", "null"),
	LangPseudo: toSet("on", "if", "else", "for", "each", "in", "is", "and", "or", "not", "reply", "save", "delete", "send", "enqueue", "call", "skip", "wait", "keep", "load", "give", "up", "with", "after", "return"),
}

var langTypes = map[Language]map[string]bool{
	LangGo:     toSet("int", "int64", "uint8", "float64", "string", "bool", "error", "byte", "rune", "any", "time", "context"),
	LangPython: toSet("int", "str", "float", "bool", "list", "dict", "tuple", "set"),
	LangLua:    toSet("redis", "tonumber", "tostring", "KEYS", "ARGV", "math"),
	LangJS:     toSet("Promise", "Array", "Map", "Set", "Error", "Response", "Request"),
	LangSQL:    toSet("INT", "BIGINT", "TEXT", "VARCHAR", "TIMESTAMP", "BOOLEAN", "JSONB"),
	LangHTTP:   toSet("Retry-After", "Content-Type", "Authorization", "X-RateLimit-Remaining", "X-RateLimit-Limit", "Host"),
	LangPseudo: toSet("database", "cache", "sessions", "session", "shard", "shards", "keys", "bucket", "queue", "primary", "replica", "origin", "copies"),
}

func toSet(words ...string) map[string]bool {
	m := make(map[string]bool, len(words))
	for _, w := range words {
		m[w] = true
	}
	return m
}

// TokenizeLine breaks a single source line into styled Tokens for lang.
func TokenizeLine(lang Language, line string) []Token {
	if lang == LangPlain || line == "" {
		return []Token{{Kind: TokPlain, Text: line}}
	}
	var out []Token
	n := len(line)
	i := 0

	emit := func(k TokenKind, s string) {
		if s == "" {
			return
		}
		if len(out) > 0 && out[len(out)-1].Kind == k {
			out[len(out)-1].Text += s
			return
		}
		out = append(out, Token{Kind: k, Text: s})
	}

	commentPrefix := ""
	switch lang {
	case LangGo, LangJS, LangHTTP:
		commentPrefix = "//"
	case LangPython, LangBash, LangPseudo:
		commentPrefix = "#"
	case LangLua, LangSQL:
		commentPrefix = "--"
	}

	kw := langKeywords[lang]
	ty := langTypes[lang]

	for i < n {
		// Whitespace run
		if line[i] == ' ' || line[i] == '\t' {
			j := i
			for j < n && (line[j] == ' ' || line[j] == '\t') {
				j++
			}
			emit(TokPlain, line[i:j])
			i = j
			continue
		}

		// Line comment
		if commentPrefix != "" && strings.HasPrefix(line[i:], commentPrefix) {
			emit(TokComment, line[i:])
			break
		}

		// Pseudocode routes ("/votes") read as one plain word.
		if lang == LangPseudo && line[i] == '/' && i+1 < n && isIdentStart(line[i+1]) {
			j := i + 1
			for j < n && (isIdentPart(line[j], true) || line[j] == '/') {
				j++
			}
			emit(TokPlain, line[i:j])
			i = j
			continue
		}

		// String literal
		if line[i] == '"' || line[i] == '\'' || line[i] == '`' {
			q := line[i]
			j := i + 1
			for j < n {
				if q != '`' && line[j] == '\\' && j+1 < n {
					j += 2
					continue
				}
				if line[j] == q {
					j++
					break
				}
				j++
			}
			kind := TokString
			// Highlight JSON keys ("field":) as types so keys stand out cleanly from string values.
			if lang == LangJSON && q == '"' {
				k := j
				for k < n && line[k] == ' ' {
					k++
				}
				if k < n && line[k] == ':' {
					kind = TokType
				}
			}
			emit(kind, line[i:j])
			i = j
			continue
		}

		// Number literal
		if unicode.IsDigit(rune(line[i])) {
			j := i + 1
			for j < n && (unicode.IsDigit(rune(line[j])) || line[j] == '.' || line[j] == '_' || line[j] == 'x' || (line[j] >= 'a' && line[j] <= 'f') || (line[j] >= 'A' && line[j] <= 'F')) {
				j++
			}
			emit(TokNumber, line[i:j])
			i = j
			continue
		}

		// Identifier / header / keyword
		if isIdentStart(line[i]) {
			j := i + 1
			for j < n && isIdentPart(line[j], lang == LangHTTP || lang == LangBash) {
				j++
			}
			word := line[i:j]
			// Check for HTTP/1.1 token
			if lang == LangHTTP && word == "HTTP" && strings.HasPrefix(line[i:], "HTTP/") {
				for j < n && line[j] != ' ' {
					j++
				}
				word = line[i:j]
			}
			switch {
			case lang == LangPseudo && word == "GET":
				emit(TokOperator, word)
			case lang == LangPseudo && (word == "POST" || word == "PUT" || word == "DELETE"):
				emit(TokFunc, word)
			case kw[word]:
				emit(TokKeyword, word)
			case ty[word]:
				emit(TokType, word)
			default:
				// Look ahead for '(' -> function call
				k := j
				for k < n && line[k] == ' ' {
					k++
				}
				if k < n && line[k] == '(' && lang != LangPseudo {
					emit(TokFunc, word)
				} else {
					emit(TokPlain, word)
				}
			}
			i = j
			continue
		}

		// Multi-char operators
		if i+1 < n {
			two := line[i : i+2]
			if two == ":=" || two == "==" || two == "!=" || two == "<=" || two == ">=" || two == "&&" || two == "||" || two == "->" || two == "=>" || two == ".." {
				emit(TokOperator, two)
				i += 2
				continue
			}
		}

		ch := line[i]
		if strings.ContainsRune("+-*/=<>!%&|^~:", rune(ch)) {
			emit(TokOperator, line[i:i+1])
			i++
			continue
		}
		if strings.ContainsRune("()[]{},.;", rune(ch)) {
			emit(TokPunct, line[i:i+1])
			i++
			continue
		}

		emit(TokPlain, line[i:i+1])
		i++
	}
	return out
}

func isIdentStart(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || b == '_'
}

func isIdentPart(b byte, allowDash bool) bool {
	if isIdentStart(b) || (b >= '0' && b <= '9') {
		return true
	}
	return allowDash && b == '-'
}
