package core

// A Match owns two disjoint scopes. Args always holds subject, ok, err.
type Match struct {
	OK, Err Binding
}

func (p *parser) matchArms(e *Expr, subject *Expr) []*Expr {
	e.Op = "match"
	e.Match = &Match{}
	args := []*Expr{subject, nil, nil}
	invalid := func(loc Span) {
		panic(Error("E1112", "parse", loc, "match requires one .ok and one .err arm").Suggest("Use .ok(n) -> expression, .err(code) -> expression."))
	}
	for arm := 0; arm < 2; arm++ {
		if arm > 0 && !p.match(",") {
			invalid(p.here().Loc)
		}
		if !p.match(".") || !p.is("name") {
			invalid(p.here().Loc)
		}
		tag := p.need("name")
		var binding *Binding
		var index int
		switch tag.Raw {
		case "ok":
			binding, index = &e.Match.OK, 1
		case "err":
			binding, index = &e.Match.Err, 2
		default:
			invalid(tag.Loc)
		}
		if args[index] != nil {
			invalid(tag.Loc)
		}
		p.need("(")
		id := p.need("name")
		*binding = Binding{Name: id.Raw, Loc: id.Loc}
		p.need(")")
		p.need("->")
		args[index] = p.expr(1)
	}
	if p.is(",") {
		invalid(p.here().Loc)
	}
	p.need(")")
	return args
}

func (c *checker) checkMatch(e *Expr, pure bool) Type {
	// Arms are checked in canonical order, which may differ from source order.
	if c.f.FirstMatch.End == 0 || e.NameLoc.Start < c.f.FirstMatch.Start {
		c.f.FirstMatch = e.NameLoc
	}
	subject := e.Args[0]
	got := c.expr(subject, pure)
	if got.Payload() == "" {
		panic(Error("E1320", "type", subject.Loc, "match expects IntResult or Result<T>, found %s", got))
	}
	arm := func(binding *Binding, t Type, body *Expr) Type {
		binding.Type = t
		c.bind(binding)
		result := c.expr(body, pure)
		delete(c.names, binding.Name)
		return result
	}
	ok := arm(&e.Match.OK, got.Payload(), e.Args[1])
	err := arm(&e.Match.Err, Text, e.Args[2])
	if ok != err {
		panic(Error("E1321", "type", e.Args[2].Loc, "match arms disagree: .ok returns %s, .err returns %s", ok, err))
	}
	e.Type = ok
	return ok
}
