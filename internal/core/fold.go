package core

import "strings"

// Reducer references are declarations resolved by Check, never runtime data.
type Reducer struct {
	Name string
	Loc  Span
}
type Fold struct {
	Init, Step Reducer
	StateSlot  int
}

func (p *parser) reducer() Reducer {
	id := p.need("name")
	r := Reducer{id.Raw, id.Loc}
	if p.match(".") {
		id = p.need("name")
		r.Name += "." + id.Raw
		r.Loc = id.Loc
	}
	return r
}
func (p *parser) foldExpr(e *Expr) {
	p.need("(")
	p.need(".")
	id := p.need("name")
	e.Op = "fold"
	e.Value = id.Raw
	e.NameLoc = id.Loc
	p.need(",")
	e.Args = []*Expr{p.expr(1)}
	p.need(",")
	init := p.reducer()
	p.need(",")
	step := p.reducer()
	p.need(")")
	e.Fold = &Fold{Init: init, Step: step}
}

func (c *checker) reducer(r *Reducer) *Func {
	if c.f.Module != "" && !strings.Contains(r.Name, ".") {
		r.Name = c.f.Module + "." + r.Name
	}
	f := c.p.ByName[r.Name]
	if f == nil || f.Test {
		panic(Error("E1207", "names", r.Loc, "unknown reducer %s", r.Name))
	}
	if f.Task {
		panic(Error("E1401", "effect", r.Loc, "foldBy requires a pure function, found task %s", r.Name))
	}
	c.functionRef(r.Loc, f)
	return f
}
func (c *checker) checkFold(e *Expr) {
	rows := e.Args[0]
	row := rows.Type.Item()
	if !row.Record() {
		panic(Error("E1315", "type", rows.Loc, "foldBy needs a list of records, found %s", rows.Type))
	}
	// Keep actual row slots, but only offer scalar labels for editor completion.
	var eligible []Field
	var key Type
	for i, field := range row.Fields() {
		if field.Type.Scalar() {
			eligible = append(eligible, field)
		}
		if field.Name == e.Value {
			e.Slot, key = i, field.Type
		}
	}
	var choices Type
	if len(eligible) > 0 {
		choices = shape(eligible)
	}
	if key == "" || !key.Scalar() {
		d := Error("E1314", "type", e.NameLoc, "no group key %s on %s", e.Value, row)
		if key != "" {
			d = Error("E1315", "type", e.NameLoc, "group key must be Int, Text or Bool, found %s", key)
		}
		d.FieldShape = choices
		panic(d)
	}
	c.p.Projections = append(c.p.Projections, Projection{e.NameLoc, choices})
	f := e.Fold
	init := c.reducer(&f.Init)
	state := init.Return
	if len(init.Params) != 1 || init.Params[0].Type != key || !state.Record() {
		panic(Error("E1316", "type", f.Init.Loc, "expected initializer (%s) -> Record, found %s", key, Signature(init)))
	}
	f.StateSlot = -1
	for i, field := range state.Fields() {
		if field.Name == e.Value && field.Type == key {
			f.StateSlot = i
			break
		}
	}
	if f.StateSlot < 0 {
		panic(Error("E1317", "type", f.Init.Loc, "initializer must return a record containing %s: %s", e.Value, key))
	}
	step := c.reducer(&f.Step)
	if len(step.Params) != 2 || step.Params[0].Type != state || step.Params[1].Type != row || step.Return != state {
		panic(Error("E1316", "type", f.Step.Loc, "expected step (%s, %s) -> %s, found %s", state, row, state, Signature(step)))
	}
	e.Type = List(state)
}
