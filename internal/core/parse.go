package core

import (
	"strconv"
)

type parser struct {
	generic    *Func
	t          []Token
	i, depth   int
	module     string
	env        *aliases
	unresolved bool
	longest    int
}

func (p *parser) here() Token      { return p.t[p.i] }
func (p *parser) prev() Span       { return p.t[p.i-1].Loc }
func (p *parser) is(k string) bool { return p.here().Kind == k }
func (p *parser) match(k string) bool {
	if p.is(k) {
		p.i++
		return true
	}
	return false
}
func (p *parser) need(k string) Token {
	t := p.here()
	if !p.match(k) {
		d := Error("E1100", "parse", t.Loc, "expected %s, found %s", k, t.Kind)
		if k == ";" {
			d.Suggest("End the preceding statement or clause with a semicolon.")
		}
		panic(d)
	}
	return t
}
func (p *parser) enter() {
	p.depth++
	if p.depth > MaxDepth {
		panic(Error("E1101", "parse", p.here().Loc, "nesting limit reached"))
	}
}
func (p *parser) leave() { p.depth-- }

func Parse(src string) (program *Program, diagnostic *Diagnostic) {
	defer catch(&diagnostic)
	tokens, d := Lex(src, false)
	if d != nil {
		return nil, d
	}
	return parseTokens(src, tokens, false)
}

// ParseUnitSyntax validates boundaries and declarations before dependencies
// are available. Never use its placeholder types as checked signatures.
func ParseUnitSyntax(src string) (program *Program, diagnostic *Diagnostic) {
	defer catch(&diagnostic)
	tokens, d := Lex(src, false)
	if d != nil {
		return nil, d
	}
	return parseTokens(src, tokens, true)
}
func parseTokens(src string, tokens []Token, syntaxOnly bool) (*Program, *Diagnostic) {
	p := parser{t: tokens}
	m, d := p.declarations(src)
	if d != nil || syntaxOnly || (!p.unresolved && len(m.Aliases) == 0) {
		return m, d
	}
	env := &aliases{known: m.Aliases, byKey: map[string]*Alias{}}
	for _, a := range m.Aliases {
		if env.byKey[a.Key()] != nil {
			return nil, Error("E1210", "names", a.Loc, "duplicate type %s", a.Key())
		}
		env.byKey[a.Key()] = a
	}
	for _, a := range m.Aliases {
		env.resolve(tokens, a, a.Loc)
	}
	q := parser{t: tokens, env: env}
	checked, d := q.declarations(src)
	if d != nil {
		return nil, d
	}
	checked.Aliases = m.Aliases
	checked.TypeRefs = env.refs
	return checked, nil
}
func (p *parser) declarations(src string) (*Program, *Diagnostic) {
	m := &Program{Source: src, ByName: map[string]*Func{}}
	p.need("edition")
	v := p.need("number")
	if v.Raw != "1" {
		return nil, Error("E1102", "parse", v.Loc, "unsupported edition %s", v.Raw)
	}
	p.need(";")
	modules := map[string]bool{}
	add := func(f *Func) {
		if len(m.Functions)+len(m.Aliases) >= MaxDecls {
			panic(Error("E1103", "parse", f.NameLoc, "declaration limit reached"))
		}
		if m.ByName[f.Key()] != nil {
			panic(Error("E1200", "names", f.NameLoc, "duplicate declaration %s", f.Key()))
		}
		m.ByName[f.Key()] = f
		m.Functions = append(m.Functions, f)
	}
	for !p.is("eof") {
		if p.here().Raw == "import" {
			return nil, Error("E1603", "link", p.here().Loc, "this source requires explicit linking").Suggest("Run eidra link with an explicit --units list and use the generated source.")
		}
		if p.match("module") {
			mod := p.need("name")
			if modules[mod.Raw] {
				return nil, Error("E1201", "names", mod.Loc, "duplicate module %s", mod.Raw)
			}
			modules[mod.Raw] = true
			p.need("{")
			p.module = mod.Raw
			for !p.match("}") {
				if p.here().Raw == "type" || p.here().Raw == "export" {
					p.aliasDecl(m)
					continue
				}
				add(p.function(mod.Raw))
			}
			p.module = ""
		} else {
			add(p.function(""))
		}
	}
	return m, nil
}

func (p *parser) function(mod string) *Func {
	start := p.here().Loc
	if mod == "" && p.match("test") {
		name := p.need("name")
		body := p.block()
		return &Func{Name: name.Raw, NameLoc: name.Loc, Loc: start.To(p.prev()), Test: true, Body: body}
	}
	task := p.match("task")
	if !task {
		p.need("fn")
	}
	name := p.need("name")
	f := &Func{Module: mod, Name: name.Raw, NameLoc: name.Loc, Task: task}
	if p.match("<") {
		p.roleBinder(f)
		defer func() { p.generic = nil }()
	}
	p.need("(")
	if !p.match(")") {
		for {
			id := p.need("name")
			p.need(":")
			b := Binding{Name: id.Raw, Loc: id.Loc, Type: p.typ()}
			if p.match("in") {
				lo := p.bound()
				p.need("..")
				hi := p.bound()
				if b.Type != Int || lo > hi {
					panic(Error("E1104", "parse", id.Loc, "expected a nonempty Int interval"))
				}
				b.Range = &Domain{lo, hi}
			}
			f.Params = append(f.Params, b)
			if len(f.Params) > MaxArgs {
				panic(Error("E1105", "parse", id.Loc, "too many parameters"))
			}
			if !p.match(",") {
				break
			}
		}
		p.need(")")
	}
	p.need("->")
	f.Return = p.typ()
	if f.Generic() {
		found := false
		for _, b := range f.Params {
			found = found || b.Type.openRole()
		}
		if !found {
			panic(Error("E1336", "type", f.RoleRefs[0], "cannot infer T: use T in at least one input parameter"))
		}
	}
	for p.is("requires") || p.is("ensures") {
		pre := p.match("requires")
		if !pre {
			p.need("ensures")
		}
		c := p.clause()
		if pre {
			f.Requires = append(f.Requires, c)
		} else {
			f.Ensures = append(f.Ensures, c)
		}
	}
	f.Body = p.block()
	f.Loc = start.To(p.prev())
	return f
}
func parseNumber(t Token, negative bool) int64 {
	raw := t.Raw
	if negative {
		raw = "-" + raw
	}
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		panic(Error("E1106", "parse", t.Loc, "integer literal outside Int range"))
	}
	return n
}
func (p *parser) bound() int64 {
	negative := p.match("-")
	return parseNumber(p.need("number"), negative)
}
func (p *parser) clause() Clause {
	id := p.need("name")
	p.need(":")
	e := p.expr(1)
	p.need(";")
	return Clause{ID: id.Raw, Loc: id.Loc.To(p.prev()), Value: e}
}
func (p *parser) block() []*Stmt {
	p.enter()
	defer p.leave()
	p.need("{")
	var body []*Stmt
	for !p.match("}") {
		body = append(body, p.statement())
	}
	return body
}
func (p *parser) statement() *Stmt {
	t := p.here()
	s := &Stmt{Op: t.Kind}
	if t.Kind == "name" && (t.Raw == "try" || t.Raw == "succeed" || t.Raw == "fail") {
		p.i++
		s.Op = t.Raw
		if s.Op == "try" {
			id := p.need("name")
			s.Binding = Binding{Name: id.Raw, Loc: id.Loc}
			p.need("=")
		}
		s.Value = p.expr(1)
		p.need(";")
		s.Loc = t.Loc.To(p.prev())
		return s
	}
	if t.Kind == "name" && (t.Raw == "break" || t.Raw == "continue") {
		p.i++
		p.need(";")
		s.Op, s.Loc = t.Raw, t.Loc.To(p.prev())
		return s
	}
	if t.Kind == "name" && t.Raw == "for" {
		p.i++
		s.Op = "for"
		item := p.need("name")
		s.Binding = Binding{Name: item.Raw, Loc: item.Loc}
		s.Traversal = &Traversal{Position: Binding{Type: Int}}
		if p.match(",") {
			id := p.need("name")
			s.Traversal.Position = Binding{Name: id.Raw, Loc: id.Loc, Type: Int}
		}
		p.need("in")
		s.Value = p.expr(1)
		for p.match("invariant") {
			s.Invariants = append(s.Invariants, p.clause())
		}
		s.Then = p.block()
		s.Loc = t.Loc.To(p.prev())
		return s
	}
	switch t.Kind {
	case "let", "var", "set":
		p.i++
		id := p.need("name")
		s.Binding = Binding{Name: id.Raw, Loc: id.Loc, Mutable: t.Kind == "var"}
		if t.Kind != "set" && p.match(":") {
			s.Binding.Type = p.typ()
		}
		p.need("=")
		s.Value = p.expr(1)
		p.need(";")
	case "if":
		p.i++
		s.Value = p.expr(1)
		s.Then = p.block()
		if p.match("else") {
			s.Else = p.block()
		}
	case "while":
		p.i++
		s.Value = p.expr(1)
		for p.match("invariant") {
			s.Invariants = append(s.Invariants, p.clause())
		}
		if p.match("decreases") {
			s.Decreases = p.expr(1)
			p.need(";")
		}
		s.Then = p.block()
	case "assert":
		p.i++
		c := p.clause()
		s.ID, s.Value = c.ID, c.Value
	case "show", "return":
		p.i++
		s.Value = p.expr(1)
		p.need(";")
	default:
		panic(Error("E1108", "parse", t.Loc, "expected a statement, found %s", t.Kind))
	}
	s.Loc = t.Loc.To(p.prev())
	return s
}

func Prec(op string) int {
	switch op {
	case "||":
		return 1
	case "&&":
		return 2
	case "==", "!=":
		return 3
	case "<", "<=", ">", ">=":
		return 4
	case "+", "-":
		return 5
	case "*", "/", "%":
		return 6
	}
	return 0
}
func measured(e *Expr) *Expr {
	e.Depth = 1
	for _, x := range e.Args {
		e.Depth = max(e.Depth, x.Depth+1)
	}
	if e.Depth > MaxDepth {
		panic(Error("E1101", "parse", e.Loc, "expression too deep"))
	}
	return e
}
func (p *parser) expr(low int) *Expr {
	p.enter()
	defer p.leave()
	a := p.prefix()
	for {
		op := p.here()
		n := Prec(op.Kind)
		if n < low {
			break
		}
		p.i++
		b := p.expr(n + 1)
		a = measured(&Expr{Op: op.Kind, Loc: a.Loc.To(b.Loc), Args: []*Expr{a, b}})
	}
	return a
}
func (p *parser) arguments(end string, limit int, call *Expr) []*Expr {
	var args []*Expr
	if !p.match(end) {
		for {
			if len(args) >= limit {
				panic(Error("E1109", "parse", p.here().Loc, "item limit reached"))
			}
			if call != nil && call.Op == "call" && call.Value == "match" && len(call.Labels) == 0 && len(args) == 1 && p.is(".") {
				return p.matchArms(call, args[0])
			}
			if call != nil {
				labelled := p.is("name") && p.t[p.i+1].Kind == "="
				if len(args) > 0 && labelled != (len(call.Labels) > 0) {
					panic(Error("E1331", "parse", p.here().Loc, "label every argument or use only positional arguments"))
				}
				if labelled {
					id := p.need("name")
					p.need("=")
					call.Labels = append(call.Labels, Target{Name: id.Raw, Loc: id.Loc})
				}
			}
			args = append(args, p.expr(1))
			if !p.match(",") {
				break
			}
		}
		p.need(end)
	}
	return args
}
func (p *parser) prefix() *Expr {
	t := p.here()
	e := &Expr{Op: t.Kind, Value: t.Raw, Loc: t.Loc, NameLoc: t.Loc}
	switch t.Kind {
	case "number":
		p.i++
		e.Op = "int"
		e.Value = strconv.FormatInt(parseNumber(t, false), 10)
	case "-", "!":
		p.i++
		if t.Kind == "-" && p.is("number") && p.t[p.i+1].Kind != "[" {
			e.Op = "int"
			e.Value = strconv.FormatInt(parseNumber(p.need("number"), true), 10)
		} else {
			if t.Kind == "-" {
				e.Op = "neg"
			}
			e.Args = []*Expr{p.expr(7)}
		}
	case "true", "false":
		p.i++
		e.Op = "bool"
	case "string":
		p.i++
		e.Op = "text"
		e.Value, _ = strconv.Unquote(t.Raw)
	case "name", "result":
		p.i++
		e.Op = "name"
		if t.Kind == "name" {
			if (t.Raw == "wrap" || t.Raw == "unwrap") && p.is("(") && p.t[p.i+1].Kind == "->" {
				p.i += 2
				e.Op = t.Raw
				e.NameLoc = p.here().Loc
				e.Value = string(p.namedType())
				e.NameLoc = e.NameLoc.To(p.prev())
				p.need(",")
				e.Args = []*Expr{p.expr(1)}
				p.need(")")
			} else if t.Raw == "admit" && p.is("(") && p.t[p.i+1].Kind == "->" {
				p.need("(")
				p.need("->")
				target := p.target()
				e.Op, e.Value, e.NameLoc = "admit", target.Name, target.Loc
				p.need(",")
				e.Args = p.arguments(")", MaxArgs, e)
			} else if (t.Raw == "collect" || t.Raw == "gather") && p.is("(") && p.t[p.i+1].Kind == "->" {
				p.collectExpr(e)
			} else if t.Raw == "foldBy" && p.is("(") && p.t[p.i+1].Kind == "." {
				p.foldExpr(e)
			} else if t.Raw == "record" && p.is("(") && p.t[p.i+1].Kind == "name" && p.t[p.i+2].Kind == ":" {
				p.recordExpr(e)
			} else if p.is(".") && p.t[p.i+1].Kind == "name" && p.t[p.i+2].Kind == "(" {
				p.i++
				id := p.need("name")
				e.NameLoc = id.Loc
				e.Value += "." + id.Raw
				p.need("(")
				e.Op = "call"
			} else if p.match("(") {
				e.Op = "call"
			}
			if e.Op == "call" {
				e.Args = p.arguments(")", MaxArgs, e)
			}
		}
	case "(":
		p.i++
		e = p.expr(1)
		p.need(")")
	case "[":
		p.i++
		e.Op = "list"
		e.Args = p.arguments("]", MaxItems, nil)
		if len(e.Args) == 0 {
			panic(Error("E1110", "parse", t.Loc, "an empty list needs a type witness").Suggest("Use a nonempty literal in this edition."))
		}
	default:
		panic(Error("E1111", "parse", t.Loc, "expected expression, found %s", t.Kind))
	}
	e.Loc = t.Loc.To(p.prev())
	measured(e)
	for p.is("[") || p.is(".") {
		if p.match(".") {
			id := p.need("name")
			e = measured(&Expr{Op: "field", Loc: e.Loc.To(id.Loc), NameLoc: id.Loc, Value: id.Raw, Args: []*Expr{e}})
			continue
		}
		p.need("[")
		index := p.expr(1)
		p.need("]")
		e = measured(&Expr{Op: "index", Loc: e.Loc.To(p.prev()), Args: []*Expr{e, index}})
	}
	return e
}
