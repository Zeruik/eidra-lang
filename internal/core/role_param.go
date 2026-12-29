package core

// After alias expansion every concrete role is qualified. The unqualified
// type T is therefore disjoint from all concrete source identities.
const roleVar Type = "T"

func (f *Func) Generic() bool { return len(f.RoleRefs) > 0 }

func (p *parser) roleBinder(f *Func) {
	id := p.need("name")
	p.need(":")
	bound := p.need("name")
	p.need(">")
	if id.Raw != "T" || bound.Raw != "role" || f.Task || f.Key() == "main" {
		panic(Error("E1336", "type", id.Loc, "only a pure non-entry function may declare <T: role>"))
	}
	if p.env != nil && p.env.byKey[f.Module+".T"] != nil {
		panic(Error("E1336", "names", id.Loc, "role parameter T conflicts with a local type alias"))
	}
	f.RoleRefs = []Span{id.Loc}
	p.generic = f
}

// These are the only open shapes. In particular, don't replace substrings
// in a concrete identifier like T.T or in a record label.
func (t Type) openRole() bool {
	switch t {
	case roleVar, "List<T>", "Result<T>", "Result<List<T>>":
		return true
	}
	return false
}

func (t Type) bindRole(r Type) Type {
	switch t {
	case roleVar:
		return r
	case "List<T>":
		return List(r)
	case "Result<T>":
		return "Result<" + r + ">"
	case "Result<List<T>>":
		return "Result<" + List(r) + ">"
	}
	return t
}

func (c *checker) roleCall(e *Expr, f *Func) Type {
	var r Type
	for i, b := range f.Params {
		got := e.Args[i].Type
		if r == "" && b.Type.openRole() {
			r = got
			if b.Type.Payload() != "" {
				r = r.Payload()
			}
			if b.Type == "List<T>" || b.Type == "Result<List<T>>" {
				r = r.Item()
			}
			if !r.Role() || b.Type.bindRole(r) != got {
				panic(Error("E1337", "type", e.Args[i].Loc, "%s parameter %s expects %s with a distinct integer role, found %s", f.Key(), b.Name, b.Type, got))
			}
		}
		require(e.Args[i].Loc, got, b.Type.bindRole(r))
	}
	// The declaration stays abstract, including when two uses share an AST.
	c.roles.call(c.f.Key(), f.Key(), r, e.NameLoc)
	view := *f
	view.RoleRefs = nil
	view.Params = append([]Binding(nil), f.Params...)
	for i := range view.Params {
		view.Params[i].Type = view.Params[i].Type.bindRole(r)
	}
	view.Return = f.Return.bindRole(r)
	detail := Signature(&view) + " [T = " + string(r) + "]"
	for i, law := range f.Ensures {
		if i == 4 {
			detail += " …"
			break
		}
		detail += " ensures " + law.ID
	}
	c.p.Refs = append(c.p.Refs, Reference{e.NameLoc, f.NameLoc, f.Name, detail, c.f.Key(), true})
	return view.Return
}
