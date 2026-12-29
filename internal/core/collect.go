package core

type Collection struct{ Mapper, Keep Target }

func (p *parser) collectExpr(e *Expr) {
	p.need("(")
	p.need("->")
	plan := &Collection{Mapper: p.target()}
	p.need(",")
	e.Args = []*Expr{p.expr(1)}
	if e.Value != "gather" && p.match(",") {
		p.need("->")
		plan.Keep = p.target()
	}
	p.need(")")
	e.Op = e.Value
	e.Collect = plan
}

func (c *checker) checkCollect(e *Expr) {
	src := e.Args[0]
	elem := src.Type.Item()
	if src.Type == Text || elem == "" {
		panic(Error("E1318", "type", src.Loc, "%s needs a list, found %s", e.Op, src.Type))
	}
	plan := e.Collect
	mapper := c.pureTarget(&plan.Mapper, e.Op)
	out := mapper.Return
	if e.Op == "gather" {
		payload := out.Payload()
		if !matchesOrdinal(mapper, elem) || !payload.ListElement() {
			panic(Error("E1328", "type", plan.Mapper.Loc, "gather expects (Int, %s) -> Result<T> with scalar, distinct integer or record T, found %s", elem, Signature(mapper)))
		}
		e.Type = "Result<" + List(payload) + ">"
		return
	}
	if !matchesOrdinal(mapper, elem) || !out.ListElement() {
		panic(Error("E1319", "type", plan.Mapper.Loc, "expected mapper (Int, %s) -> scalar, distinct integer or Record, found %s", elem, Signature(mapper)))
	}
	if plan.Keep.Name != "" {
		keep := c.pureTarget(&plan.Keep, "collect")
		if !matchesOrdinal(keep, out) || keep.Return != Bool {
			panic(Error("E1319", "type", plan.Keep.Loc, "expected predicate (Int, %s) -> Bool, found %s", out, Signature(keep)))
		}
	}
	e.Type = List(out)
}

func matchesOrdinal(f *Func, elem Type) bool {
	return len(f.Params) == 2 && f.Params[0].Type == Int && f.Params[1].Type == elem
}
