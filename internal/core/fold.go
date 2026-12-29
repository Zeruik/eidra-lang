package core

import "strings"

// Target references are declarations resolved by Check, never runtime data.
type Target struct {
	Name string
	Loc  Span
}
type Fold struct {
	Init, Step Target
	StateSlot  int
}

func (p *parser) target() Target {
	id := p.need("name")
	r := Target{id.Raw, id.Loc}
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
	init := p.target()
	p.need(",")
	step := p.target()
	p.need(")")
	e.Fold = &Fold{Init: init, Step: step}
}

func (c *checker) pureTarget(r *Target, form string) *Func {
	if c.f.Module != "" && !strings.Contains(r.Name, ".") {
		r.Name = c.f.Module + "." + r.Name
	}
	f := c.p.ByName[r.Name]
	if f == nil || f.Test {
		panic(Error("E1207", "names", r.Loc, "unknown function %s", r.Name))
	}
	if f.Task {
		panic(Error("E1401", "effect", r.Loc, "%s requires a pure function, found task %s", form, r.Name))
	}
	if f.Generic() {
		panic(Error("E1338", "type", r.Loc, "%s requires a concrete target, found %s", form, Signature(f)).Suggest("Call the generic function from a concrete wrapper."))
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
	init := c.pureTarget(&f.Init, "foldBy")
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
	step := c.pureTarget(&f.Step, "foldBy")
	if len(step.Params) != 2 || step.Params[0].Type != state || step.Params[1].Type != row || step.Return != state {
		panic(Error("E1316", "type", f.Step.Loc, "expected step (%s, %s) -> %s, found %s", state, row, state, Signature(step)))
	}
	e.Type = List(state)
}
