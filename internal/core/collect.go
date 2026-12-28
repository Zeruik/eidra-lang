package core

type Collection struct{ Mapper, Keep Target }

func (p *parser) collectExpr(e *Expr) {
	p.need("(")
	p.need("->")
	plan := &Collection{Mapper: p.target()}
	p.need(",")
	e.Args = []*Expr{p.expr(1)}
	if p.match(",") {
		p.need("->")
		plan.Keep = p.target()
	}
	p.need(")")
	e.Op = "collect"
	e.Collect = plan
}

func (c *checker) checkCollect(e *Expr) {
	src := e.Args[0]
	elem := src.Type.Item()
	if src.Type == Text || elem == "" {
		panic(Error("E1318", "type", src.Loc, "collect needs a list, found %s", src.Type))
	}
	plan := e.Collect
	mapper := c.pureTarget(&plan.Mapper, "collect")
	out := mapper.Return
	if !matchesOrdinal(mapper, elem) || !(out.Scalar() || out.Record()) {
		panic(Error("E1319", "type", plan.Mapper.Loc, "expected mapper (Int, %s) -> scalar or Record, found %s", elem, Signature(mapper)))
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
