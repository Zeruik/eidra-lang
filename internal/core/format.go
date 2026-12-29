package core

import "strings"

// Format rewrites only gaps between tokens. Re-lex before returning so even
// an ambiguous pair of adjacent operators cannot change tokenization.
func Format(src string) (string, *Diagnostic) {
	if _, d := Parse(src); d != nil {
		return "", d.At(src)
	}
	ts, d := Lex(src, true)
	if d != nil {
		return "", d.At(src)
	}
	var out strings.Builder
	depth := 0
	prev := ""
	prevEnd := 0
	unary, angle := false, 0
	for i, t := range ts {
		k := t.Kind
		if k == "eof" {
			break
		}
		if k == "}" {
			depth--
		}
		line := k == "}" || prev == "{" || prev == ";" || prev == "comment" || (prev == "}" && k != "else")
		switch k {
		case "requires", "ensures", "invariant", "decreases":
			line = true
		case "comment":
			gap := src[prevEnd:t.Loc.Start]
			line = strings.ContainsAny(gap, "\r\n")
		}
		if prev != "" {
			if line {
				out.WriteByte('\n')
				if (prev == ";" && depth == 0 && (k == "fn" || k == "task" || k == "module" || k == "test" || k == "comment")) ||
					(prev == "}" && (k == "fn" || k == "task" || k == "test" || k == "module")) {
					out.WriteByte('\n')
				}
				out.WriteString(strings.Repeat("    ", depth))
			} else {
				tight := prev == "(" || prev == "[" || prev == "." || prev == ".." || unary ||
					k == ")" || k == "]" || k == "," || (k == "." && prev != ",") || k == ".." || k == ";" || k == ":"
				if k == "(" && (prev == "name" || prev == ">" && i >= 7 && ts[i-7].Kind == "fn" && ts[i-5].Kind == "<") {
					tight = true
				}
				if k == "[" && canEnd(prev) {
					tight = true
				}
				if k == "<" && (prev == "List" || resultAngle(ts, i) || i >= 2 && ts[i-2].Kind == "fn") {
					angle++
					tight = true
				}
				if angle > 0 && (prev == "<" || k == ">") {
					tight = true
				}
				if k == ">" && angle > 0 {
					angle--
				}
				if !tight {
					out.WriteByte(' ')
				}
			}
		}
		out.WriteString(t.Raw)
		if k == "{" {
			depth++
		}
		unary = k == "!" || (k == "-" && !canEnd(prev))
		prev = k
		prevEnd = t.Loc.End
	}
	out.WriteByte('\n')
	formatted := out.String()
	after, err := Lex(formatted, true)
	if err != nil || len(ts) != len(after) {
		return "", Error("E1500", "format", Span{}, "refusing a token-changing edit")
	}
	for i, t := range ts {
		if t.Raw != after[i].Raw || t.Kind != after[i].Kind {
			return "", Error("E1500", "format", t.Loc, "refusing a token-changing edit")
		}
	}
	return formatted, nil
}
func canEnd(k string) bool {
	switch k {
	case "name", "result", "number", "string", "true", "false", ")", "]":
		return true
	}
	return false
}

// Keep a comparison like "let ok = Result < n" distinct from type syntax.
func resultAngle(ts []Token, i int) bool {
	if i < 2 || ts[i-1].Raw != "Result" {
		return false
	}
	switch ts[i-2].Kind {
	case "->", ":":
		return true
	case "=":
		return i >= 4 && ts[i-4].Raw == "type"
	}
	return false
}
