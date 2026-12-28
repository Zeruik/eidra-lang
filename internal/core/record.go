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
	for _, pair := range strings.Split(string(t[7:len(t)-1]), ",") {
		name, typ, _ := strings.Cut(pair, ":")
		fs = append(fs, Field{name, Type(typ)})
	}
	return fs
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
func (p *parser) recordType() Type {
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
		if !p.match("Int") && !p.match("Bool") && !p.match("Text") {
			if t.Kind != "name" || t.Raw != "IntResult" {
				panic(Error("E1313", "type", t.Loc, "expected Int, Bool, Text or IntResult field"))
			}
			p.i++
		}
		fields = append(fields, Field{id.Raw, Type(t.Raw)})
		if !p.match(",") {
			break
		}
	}
	p.need(")")
	return shape(fields)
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
		if !x.Type.Scalar() && x.Type != IntResult {
			panic(Error("E1313", "type", x.Loc, "field %s needs Int, Bool, Text or IntResult", labels[i]))
		}
		fields = append(fields, Field{labels[i], x.Type})
	}
	e.Type = shape(fields)
}
func (c *checker) project(e *Expr) {
	t := e.Args[0].Type
	for i, field := range t.Fields() {
		if e.Value == field.Name {
			e.Slot = i
			e.Type = field.Type
			c.p.Projections = append(c.p.Projections, Projection{e.NameLoc, t})
			return
		}
	}
	d := Error("E1314", "type", e.NameLoc, "no field %s on %s", e.Value, t)
	d.FieldShape = t
	panic(d)
}
