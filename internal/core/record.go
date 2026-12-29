package core

import (
	"sort"
	"strings"
)

type Field struct {
	Name string
	Type Type
}
type Projection struct {
	Loc   Span
	Shape Type
}

func (t Type) Record() bool { return strings.HasPrefix(string(t), "Record(") }
func (t Type) Fields() []Field {
	if !t.Record() {
		return nil
	}
	var fs []Field
	// Commas inside a child shape do not advance the parent's slot.
	start, depth := 7, 0
	for i := start; i < len(t); i++ {
		switch t[i] {
		case '(':
			depth++
			continue
		case ')':
			if depth > 0 {
				depth--
				continue
			}
		case ',':
			if depth > 0 {
				continue
			}
		default:
			continue
		}
		name, typ, _ := strings.Cut(string(t[start:i]), ":")
		fs = append(fs, Field{name, Type(typ)})
		start = i + 1
	}
	return fs
}

const maxRecordDepth = 3
const maxRecordFields = 16

// Inferred fields may come from variables and calls, so bound the expanded
// canonical shape even when the expression is only one level deep.
func checkedShape(fields []Field, loc Span) Type {
	t := shape(fields)
	depth, total := 0, 0
	for _, ch := range t {
		switch ch {
		case '(':
			depth++
		case ')':
			depth--
		case ':':
			total++
		}
		if depth > maxRecordDepth || total > maxRecordFields {
			panic(Error("E1322", "type", loc, "records allow at most %d levels and %d fields in total", maxRecordDepth, maxRecordFields))
		}
	}
	return t
}
func shape(fields []Field) Type {
	sort.Slice(fields, func(i, j int) bool { return fields[i].Name < fields[j].Name })
	var parts []string
	for _, f := range fields {
		parts = append(parts, f.Name+":"+string(f.Type))
	}
	return Type("Record(" + strings.Join(parts, ",") + ")")
}
func (p *parser) label(seen map[string]bool) Token {
	id := p.need("name")
	if seen[id.Raw] {
		panic(Error("E1120", "parse", id.Loc, "duplicate field %s", id.Raw))
	}
	if len(seen) >= 8 || len(id.Raw) > 24 {
		panic(Error("E1121", "parse", id.Loc, "records allow up to 8 fields with labels of at most 24 bytes"))
	}
	seen[id.Raw] = true
	p.need(":")
	return id
}
func (p *parser) recordType() Type { return p.recordAt(1) }
func (p *parser) recordAt(depth int) Type {
	loc := p.here().Loc
	if depth > maxRecordDepth {
		panic(Error("E1322", "type", loc, "record nesting exceeds %d levels", maxRecordDepth))
	}
	p.i++
	p.need("(")
	if p.is(")") {
		panic(Error("E1121", "parse", p.here().Loc, "a record needs at least one field"))
	}
	seen := map[string]bool{}
	var fields []Field
	for {
		id := p.label(seen)
		t := p.here()
		typ := p.fieldType(depth + 1)
		if typ == roleVar {
			panic(Error("E1338", "type", t.Loc, "T is not supported in record fields"))
		}
		if !typ.Scalar() && typ != IntResult && !typ.Role() && !typ.Record() {
			panic(Error("E1313", "type", t.Loc, "record fields need Int, Bool, Text, distinct Int, IntResult or Record, found %s", typ))
		}
		fields = append(fields, Field{id.Raw, typ})
		if !p.match(",") {
			break
		}
	}
	p.need(")")
	return checkedShape(fields, loc)
}
func (p *parser) recordExpr(e *Expr) {
	e.Op = "record"
	p.need("(")
	seen := map[string]bool{}
	var labels []string
	for {
		labels = append(labels, p.label(seen).Raw)
		e.Args = append(e.Args, p.expr(1))
		if !p.match(",") {
			break
		}
	}
	p.need(")")
	e.Value = strings.Join(labels, ",")
}
func (c *checker) checkRecord(e *Expr) {
	labels := strings.Split(e.Value, ",")
	var fields []Field
	for i, x := range e.Args {
		if x.Type == roleVar {
			panic(Error("E1338", "type", x.Loc, "T is not supported in record fields"))
		}
		if !x.Type.Scalar() && x.Type != IntResult && !x.Type.Role() && !x.Type.Record() {
			panic(Error("E1313", "type", x.Loc, "field %s needs Int, Bool, Text, distinct Int, IntResult or Record", labels[i]))
		}
		fields = append(fields, Field{labels[i], x.Type})
	}
	e.Type = checkedShape(fields, e.Loc)
}
func (c *checker) project(t Type, name string, loc Span) (int, Type) {
	for i, field := range t.Fields() {
		if name == field.Name {
			c.p.Projections = append(c.p.Projections, Projection{loc, t})
			return i, field.Type
		}
	}
	d := Error("E1314", "type", loc, "no field %s on %s", name, t)
	d.FieldShape = t
	panic(d)
}
