package core

import "strings"

// Expanded is structural for ordinary aliases and qualified for distinct integers.
type Alias struct {
	Module, Name       string
	Public, Distinct   bool
	Loc                Span
	Expanded           Type
	start, end, height int
}

func (a *Alias) Key() string { return a.Module + "." + a.Name }
func (a *Alias) Detail() string {
	if a.Distinct {
		return "type " + a.Key() + " = distinct Int"
	}
	return "type " + a.Key() + " = " + string(a.Expanded)
}

type aliases struct {
	byKey map[string]*Alias
	known []*Alias
	path  []string
	refs  []Reference
}

func (p *parser) aliasDecl(m *Program) {
	public := p.here().Raw == "export"
	if public {
		p.i++
	}
	if p.here().Raw != "type" {
		panic(Error("E1122", "parse", p.here().Loc, "expected export type"))
	}
	p.i++
	id := p.need("name")
	if id.Raw[0] < 'A' || id.Raw[0] > 'Z' || id.Raw == "Record" || id.Raw == "IntResult" {
		panic(Error("E1210", "names", id.Loc, "expected an uppercase alias name distinct from built-in types"))
	}
	p.need("=")
	if p.env != nil {
		p.i = p.env.byKey[p.module+"."+id.Raw].end
		return
	}
	if len(m.Aliases)+len(m.Functions) >= MaxDecls {
		panic(Error("E1103", "parse", id.Loc, "declaration limit reached"))
	}
	a := &Alias{Module: p.module, Name: id.Raw, Public: public, Loc: id.Loc, start: p.i}
	if p.here().Raw == "distinct" && p.t[p.i+1].Kind == "Int" {
		a.Distinct = true
		p.i += 2
	} else {
		p.typ()
	}
	p.need(";")
	a.end = p.i
	m.Aliases = append(m.Aliases, a)
}

const maxAliasPath = 16

func (env *aliases) resolve(tokens []Token, a *Alias, loc Span) Type {
	key := a.Key()
	for _, k := range env.path {
		if k == key {
			panic(Error("E1213", "names", loc, "type alias cycle: %s", strings.Join(append(env.path, key), " -> ")))
		}
	}
	if len(env.path)+max(1, a.height) > maxAliasPath {
		panic(Error("E1214", "type", loc, "type expansion exceeds %d aliases at %s", maxAliasPath, key))
	}
	if a.Expanded == "" {
		env.path = append(env.path, key)
		if a.Distinct {
			a.Expanded = Type(key)
			a.height = 1
		} else {
			part := parser{t: tokens, i: a.start, module: a.Module, env: env}
			a.Expanded = part.typ()
			part.need(";")
			a.height = part.longest + 1
		}
		env.path = env.path[:len(env.path)-1]
		env.refs = append(env.refs, Reference{a.Loc, a.Loc, a.Name, a.Detail(), AliasScope, false})
	}
	return a.Expanded
}

const AliasScope = "$type"

func (p *parser) namedType() Type {
	id := p.need("name")
	mod := p.module
	qualified := p.is(".")
	if p.generic != nil && !qualified && id.Raw == "T" {
		p.generic.RoleRefs = append(p.generic.RoleRefs, id.Loc)
		return roleVar
	}
	if p.match(".") {
		mod = id.Raw
		id = p.need("name")
	}
	if p.env == nil {
		p.unresolved = true
		return Int
	}
	key := mod + "." + id.Raw
	a := p.env.byKey[key]
	if a == nil {
		var choices []string
		for _, candidate := range p.env.known {
			if candidate.Name == id.Raw && candidate.Public {
				choices = append(choices, candidate.Key())
			}
		}
		if !qualified && len(choices) > 1 {
			panic(Error("E1215", "names", id.Loc, "ambiguous type %s, qualify explicitly: %s", id.Raw, strings.Join(choices, ", ")))
		}
		panic(Error("E1211", "names", id.Loc, "unknown type %s", strings.TrimPrefix(key, ".")).Suggest("Use a local alias or a qualified exported type."))
	}
	if !a.Public && p.module != a.Module {
		panic(Error("E1212", "names", id.Loc, "type %s is private", key))
	}
	result := p.env.resolve(p.t, a, id.Loc)
	p.longest = max(p.longest, a.height)
	p.env.refs = append(p.env.refs, Reference{id.Loc, a.Loc, id.Raw, a.Detail(), AliasScope, false})
	return result
}
func (p *parser) fieldType(depth int) Type {
	t := p.here()
	if t.Kind == "name" && t.Raw == "Record" && p.t[p.i+1].Kind == "(" {
		return p.recordAt(depth)
	}
	if p.match("Int") || p.match("Bool") || p.match("Text") {
		return Type(t.Raw)
	}
	if t.Kind == "name" {
		if t.Raw == "IntResult" && p.t[p.i+1].Kind != "." {
			p.i++
			return IntResult
		}
		return p.namedType()
	}
	panic(Error("E1313", "type", t.Loc, "expected a scalar, IntResult, record or field alias"))
}
func (p *parser) typ() Type {
	if p.is("name") && p.here().Raw == "Result" && p.t[p.i+1].Kind == "<" {
		p.i += 2
		loc := p.here().Loc
		if p.here().Raw == "Result" && p.t[p.i+1].Kind == "<" {
			panic(Error("E1325", "type", loc, "Result requires a scalar, distinct integer, record or list payload"))
		}
		t := p.listOrLeaf()
		p.need(">")
		if !t.ListElement() && t.Item() == "" {
			panic(Error("E1325", "type", loc, "Result requires a scalar, distinct integer, record or list payload, found %s", t))
		}
		if t == Int {
			return IntResult
		}
		return "Result<" + t + ">"
	}
	return p.listOrLeaf()
}
func (p *parser) listOrLeaf() Type {
	list := p.match("List")
	if list {
		p.need("<")
	}
	loc := p.here().Loc
	if p.is("List") {
		panic(Error("E1107", "parse", loc, "nested lists are unsupported"))
	}
	t := p.fieldType(1)
	if !list {
		return t
	}
	p.need(">")
	if !t.ListElement() {
		panic(Error("E1107", "type", loc, "List requires a scalar, distinct integer or Record, found %s", t))
	}
	return List(t)
}
