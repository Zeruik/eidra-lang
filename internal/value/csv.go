package value

import (
	"strings"
	"unicode/utf8"

	"github.com/Zeruik/eidra-lang/internal/core"
)

type csvFault struct {
	code           string
	row, field, at int
}

// Delimiters are ASCII. Every returned slice ends on a UTF-8 boundary.
// A nil visitor validates and counts before any output is allocated.
func scanCSV(s string, single bool, emit func(string), visit func(row, field, start, end int, quoted bool)) (int, csvFault) {
	if !single && s == "" {
		return 0, csvFault{}
	}
	row, field, start, i := 1, 1, 0, 0
	fail := func(code string) (int, csvFault) { return 0, csvFault{code, row, field, i} }
	for {
		if row > core.MaxItems {
			return fail("csv_rows")
		}
		if field > core.MaxItems {
			return fail("csv_fields")
		}
		first := i
		quoted := i < len(s) && s[i] == '"'
		if quoted {
			i++
			for {
				if i == len(s) {
					return fail("csv_unclosed")
				}
				i++
				if s[i-1] != '"' {
					continue
				}
				if i < len(s) && s[i] == '"' {
					i++
					continue
				}
				break
			}
		} else {
			for i < len(s) && s[i] != ',' && s[i] != '\n' && s[i] != '\r' {
				if s[i] == '"' {
					return fail("csv_quote")
				}
				i++
			}
		}
		if visit != nil {
			visit(row, field, first, i, quoted)
		}
		if single && emit != nil {
			emit(decodeCSV(s[first:i], quoted))
		}
		if i < len(s) && s[i] == ',' {
			i++
			field++
			continue
		}
		if i < len(s) && s[i] != '\r' && s[i] != '\n' {
			return fail("csv_tail")
		}
		if single {
			if i < len(s) {
				return fail("csv_separator")
			}
			return field, csvFault{}
		}
		if emit != nil {
			emit(s[start:i])
		}
		if i < len(s) && s[i] == '\r' {
			if i+1 == len(s) || s[i+1] != '\n' {
				return fail("csv_cr")
			}
			i++
		}
		if i < len(s) {
			i++
		}
		if i == len(s) {
			return row, csvFault{}
		}
		row++
		field = 1
		start = i
	}
}

func decodeCSV(raw string, quoted bool) string {
	if quoted {
		return strings.ReplaceAll(raw[1:len(raw)-1], `""`, `"`)
	}
	return raw
}

func (b *Budget) csvTable(loc core.Span, s string) Value {
	b.charge(loc, 3*(1+len(s)/32))
	n := 0
	_, fault := scanCSV(s, false, nil, func(_, _, _, _ int, _ bool) { n++ })
	if fault.code != "" {
		return b.Outcome(loc, core.CSVTable, false, Text(fault.code))
	}
	if n > core.MaxItems {
		return b.Outcome(loc, core.CSVTable, false, Text("csv_cells"))
	}
	b.Reserve(loc, n*96+len(s))
	cells := make([]Value, 0, n)
	// Advance the scalar cursor over each delimiter and raw field exactly once.
	cursor, pos := 0, 0
	scanCSV(s, false, nil, func(row, field, start, end int, quoted bool) {
		b.Tick(loc)
		pos += utf8.RuneCountInString(s[cursor:start])
		offset := pos
		pos += utf8.RuneCountInString(s[start:end])
		cursor = end
		cell := b.Record(loc, core.CSVCell, "end,field,offset,row,value", []Value{Int(int64(pos)), Int(int64(field)), Int(int64(offset)), Int(int64(row)), Text(decodeCSV(s[start:end], quoted))})
		cells = append(cells, cell)
	})
	return b.Outcome(loc, core.CSVTable, true, Value{T: core.List(core.CSVCell), L: cells})
}

func (b *Budget) csvRead(loc core.Span, op, s string) Value {
	single := op == "$csvFields"
	// Cover validation plus either materialization or scalar positioning.
	b.charge(loc, 2*(1+len(s)/32))
	count, f := scanCSV(s, single, nil, nil)
	if op == "$csvIssue" {
		return b.Record(loc, core.CSVIssue, "code,field,offset,row", []Value{Text(f.code), Int(int64(f.field)), Int(int64(utf8.RuneCountInString(s[:f.at]))), Int(int64(f.row))})
	}
	if f.code != "" {
		return b.Outcome(loc, core.CSVParts, false, Text(f.code))
	}
	b.Reserve(loc, count*96+len(s))
	items := make([]Value, 0, count)
	scanCSV(s, single, func(x string) { items = append(items, Text(x)) }, nil)
	return b.Outcome(loc, core.CSVParts, true, Value{T: core.List(core.Text), L: items})
}

func (b *Budget) csvLine(loc core.Span, items []Value) Value {
	const result core.Type = "Result<Text>"
	if len(items) == 0 {
		return b.Outcome(loc, result, false, Text("csv_no_fields"))
	}
	size := len(items) - 1
	for _, item := range items {
		b.charge(loc, 2*(1+len(item.S)/32))
		size += 2 + len(item.S) + strings.Count(item.S, `"`)
		if size > core.MaxText {
			return b.Outcome(loc, result, false, Text("csv_size"))
		}
	}
	b.Reserve(loc, size)
	var out strings.Builder
	out.Grow(size)
	for i, item := range items {
		if i != 0 {
			out.WriteByte(',')
		}
		out.WriteByte('"')
		for j := 0; j < len(item.S); j++ {
			if item.S[j] == '"' {
				out.WriteByte('"')
			}
			out.WriteByte(item.S[j])
		}
		out.WriteByte('"')
	}
	return b.Outcome(loc, result, true, Text(out.String()))
}
