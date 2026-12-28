package core

import (
	"strings"
	"unicode/utf8"
)

type Token struct {
	Kind string
	Raw  string
	Loc  Span
}

func letter(c byte) bool { return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }
func digit(c byte) bool  { return c >= '0' && c <= '9' }
func word(s string) string {
	switch s {
	case "edition", "module", "fn", "task", "test", "let", "var", "set", "if", "else", "while", "return", "requires", "ensures", "assert", "invariant", "decreases", "in", "result", "true", "false", "show", "Int", "Bool", "Text", "List":
		return s
	}
	return "name"
}
func ValidName(name string) bool {
	if len(name) == 0 || len(name) > 80 || word(name) != "name" || !letter(name[0]) {
		return false
	}
	for i := 1; i < len(name); i++ {
		if !letter(name[i]) && !digit(name[i]) {
			return false
		}
	}
	return true
}

func Lex(s string, comments bool) ([]Token, *Diagnostic) {
	if len(s) > MaxSource {
		return nil, Error("E1000", "lex", Span{}, "file exceeds %d bytes", MaxSource)
	}
	if !utf8.ValidString(s) {
		for i := 0; i < len(s); {
			r, n := utf8.DecodeRuneInString(s[i:])
			if r == utf8.RuneError && n == 1 {
				return nil, Error("E1001", "lex", Span{i, i + 1}, "invalid UTF-8 byte")
			}
			i += n
		}
	}
	var out []Token
	for i := 0; i < len(s); {
		start := i
		c := s[i]
		i++
		var kind string
		switch {
		case c == ' ' || c == '\n' || c == '\t' || c == '\r':
			continue
		case c == '/' && i < len(s) && s[i] == '/':
			for i < len(s) && s[i] != '\n' && s[i] != '\r' {
				i++
			}
			if !comments {
				continue
			}
			kind = "comment"
		case letter(c):
			for i < len(s) && (letter(s[i]) || digit(s[i])) {
				i++
			}
			if i-start > 80 {
				return nil, Error("E1002", "lex", Span{start, i}, "identifier exceeds 80 bytes")
			}
			kind = word(s[start:i])
		case digit(c):
			for i < len(s) && digit(s[i]) {
				i++
			}
			if i-start > 19 {
				return nil, Error("E1003", "lex", Span{start, i}, "integer literal outside Int range")
			}
			kind = "number"
		case c == '"':
			for i < len(s) && s[i] != '"' {
				if s[i] < 32 || s[i] == 127 {
					return nil, Error("E1004", "lex", Span{i, i + 1}, "control character in text literal")
				}
				if s[i] == '\\' {
					i++
					if i == len(s) || !strings.ContainsRune("\"\\ntr", rune(s[i])) {
						return nil, Error("E1005", "lex", Span{i - 1, min(i+1, len(s))}, "invalid escape sequence")
					}
				}
				i++
			}
			if i == len(s) {
				return nil, Error("E1006", "lex", Span{start, i}, "unterminated text literal")
			}
			i++
			if i-start-2 > MaxText {
				return nil, Error("E1007", "lex", Span{start, i}, "text literal too long")
			}
			kind = "string"
		default:
			if i < len(s) {
				switch s[start : i+1] {
				case "->", "..", "==", "!=", "<=", ">=", "&&", "||":
					i++
					kind = s[start:i]
				}
			}
			if kind == "" {
				if !strings.ContainsRune("(){}[]<>.,:;+-*/%=!", rune(c)) {
					r, n := utf8.DecodeRuneInString(s[start:])
					return nil, Error("E1008", "lex", Span{start, start + n}, "unexpected character %U", r)
				}
				kind = s[start:i]
			}
		}
		if len(out) >= MaxTokens {
			return nil, Error("E1009", "lex", Span{start, i}, "token limit reached")
		}
		out = append(out, Token{kind, s[start:i], Span{start, i}})
	}
	return append(out, Token{"eof", "", Span{len(s), len(s)}}), nil
}
