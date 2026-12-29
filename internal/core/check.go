package core

import (
	"fmt"
	"strings"
)

type checker struct {
	roleLaw bool
	roles   *roleGraph
	loops   int
	p       *Program
	f       *Func
	names   map[string]Binding
	ids     map[string]bool
}

func Check(p *Program) (d *Diagnostic) {
	defer catch(&d)
	p.Refs = append([]Reference(nil), p.TypeRefs...)
	p.Projections = nil
	p.RoleInstances = nil
	var roles roleGraph
	for _, f := range p.Functions {
		if Builtin(f.Name) {
			return Error("E1202", "names", f.NameLoc, "reserved builtin %s", f.Name)
		}
		f.Slots = nil
		f.FirstMatch = Span{}
		c := checker{roles: &roles, p: p, f: f, names: map[string]Binding{}, ids: map[string]bool{}}
		c.functionRef(f.NameLoc, f)
		for _, loc := range f.RoleRefs {
			p.Refs = append(p.Refs, Reference{loc, f.RoleRefs[0], "T", "T: opaque distinct integer role", AliasScope, false})
		}
		if f.Key() == "main" && f.Return.ContainsRole() {
			return Error("E1335", "type", f.NameLoc, "main must project %s through a module function before returning", f.Return)
		}
		for i := range f.Params {
			c.bind(&f.Params[i])
		}
		for _, r := range f.Requires {
			c.clause(r)
		}
		if !f.Test {
			c.names["result"] = Binding{Name: "result", Type: f.Return, Slot: -1}
			c.roleLaw = f.Generic()
			for _, r := range f.Ensures {
				c.clause(r)
			}
			c.roleLaw = false
			delete(c.names, "result")
		}
		if !c.block(f.Body) && !f.Test {
			return Error("E1300", "type", f.NameLoc, "missing return in %s", f.Key()).Suggest("Return a value on every path.")
		}
	}
	return roles.finish(p)
}

// Extension calls can be shadowed by existing declarations.
type signature struct {
	out  Type
	args []Type
}

const CSVCell Type = "Record(end:Int,field:Int,offset:Int,row:Int,value:Text)"
const CSVTable Type = "Result<List<" + CSVCell + ">>"
const CSVParts Type = "Result<List<Text>>"
const CSVIssue Type = "Record(code:Text,field:Int,offset:Int,row:Int)"

var extensions = map[string]signature{
	"csvTable":  {CSVTable, []Type{Text}},
	"csvRows":   {CSVParts, []Type{Text}},
	"csvFields": {CSVParts, []Type{Text}},
	"csvIssue":  {CSVIssue, []Type{Text}},
	"csvLine":   {"Result<Text>", []Type{List(Text)}},
	"parseInt":  {List(Int), []Type{Text}},
	"split":     {List(Text), []Type{Text, Text}},
	"readInt":   {IntResult, []Type{Text}},
	"okInt":     {IntResult, []Type{Int}},
	"errInt":    {IntResult, []Type{Text}},
	"isOk":      {Bool, []Type{IntResult}},
	"errorCode": {Text, []Type{IntResult}},
	"valueOr":   {Int, []Type{IntResult, Int}},
}

func Extension(name string) bool { _, ok := extensions[name]; return ok }
func Builtin(name string) bool {
	return name == "len" || name == "text" || name == "push" || strings.HasPrefix(name, "$") && Extension(name[1:])
}
func Signature(f *Func) string {
	if f.Test {
		return "test " + f.Name
	}
	kind := "fn"
	if f.Task {
		kind = "task"
	}
	args := make([]string, len(f.Params))
	for i, b := range f.Params {
		args[i] = b.Name + ": " + string(b.Type)
		if r := b.Range; r != nil {
			args[i] += fmt.Sprintf(" in %d..%d", r.Lo, r.Hi)
		}
	}
	name := f.Key()
	if f.Generic() {
		name += "<T: role>"
	}
	return fmt.Sprintf("%s %s(%s) -> %s", kind, name, strings.Join(args, ", "), f.Return)
}
func (c *checker) functionRef(loc Span, f *Func) {
	c.p.Refs = append(c.p.Refs, Reference{loc, f.NameLoc, f.Name, Signature(f), c.f.Key(), true})
}
func (c *checker) ref(loc Span, b Binding) {
	if b.Name != "result" {
		c.p.Refs = append(c.p.Refs, Reference{loc, b.Loc, b.Name, b.Name + ": " + string(b.Type), c.f.Key(), false})
	}
}
func (c *checker) bind(b *Binding) {
	if _, ok := c.names[b.Name]; ok {
		panic(Error("E1203", "names", b.Loc, "duplicate binding %s", b.Name))
	}
	if len(c.f.Slots) >= MaxSlots {
		panic(Error("E1204", "names", b.Loc, "local variable limit reached"))
	}
	b.Slot = len(c.f.Slots)
	c.f.Slots = append(c.f.Slots, b.Type)
	c.names[b.Name] = *b
	c.ref(b.Loc, *b)
}
func (c *checker) lookup(name string, loc Span) Binding {
	b, ok := c.names[name]
	if !ok {
		panic(Error("E1205", "names", loc, "unknown binding %s", name).Suggest("Check spelling and scope. result is available only in ensures."))
	}
	c.ref(loc, b)
	return b
}
func require(loc Span, got, want Type) {
	if got == IntResult && want == Int {
		panic(Error("E1312", "type", loc, "expected Int, found IntResult").Suggest("Check isOk and use valueOr with an explicit fallback."))
	}
	if got != want {
		if path := roleMismatch(got, want, "value"); path != "" && path != "value" {
			panic(Error("E1301", "type", loc, "role mismatch at %s: expected %s, found %s", path, want, got).Suggest("Preserve the defining module and distinct type at this position."))
		}
		panic(Error("E1301", "type", loc, "expected %s, found %s", want, got).Suggest("Use matching types. No implicit conversions are performed."))
	}
}
func (c *checker) clause(r Clause) {
	if c.ids[r.ID] {
		panic(Error("E1206", "names", r.Loc, "duplicate contract ID %s", r.ID))
	}
	c.ids[r.ID] = true
	require(r.Value.Loc, c.expr(r.Value, true), Bool)
}
func (c *checker) loopBody(s *Stmt) {
	c.loops++
	c.block(s.Then)
	c.loops--
}

// block reports no fallthrough. Loop exits are consumed by loopBody.
func (c *checker) block(stmts []*Stmt) bool {
	var locals []string
	stops := false
	for _, s := range stmts {
		if stops {
			panic(Error("E1302", "type", s.Loc, "unreachable statement"))
		}
		switch s.Op {
		case "try", "succeed", "fail":
			payload := c.f.Return.Payload()
			if payload == "" {
				panic(Error("E1326", "type", s.Loc, "%s requires a result-returning function or task", s.Op))
			}
			t := c.expr(s.Value, false)
			if s.Op == "try" {
				if t.Payload() == "" {
					panic(Error("E1327", "type", s.Value.Loc, "try expects a result, found %s", t))
				}
				s.Binding.Type = t.Payload()
				c.bind(&s.Binding)
				locals = append(locals, s.Binding.Name)
			} else {
				if s.Op == "fail" {
					payload = Text
				}
				require(s.Value.Loc, t, payload)
				stops = true
			}
		case "let", "var":
			t := c.expr(s.Value, false)
			if s.Binding.Type != "" {
				require(s.Value.Loc, t, s.Binding.Type)
			}
			s.Binding.Type = t
			c.bind(&s.Binding)
			locals = append(locals, s.Binding.Name)
		case "set":
			b := c.lookup(s.Binding.Name, s.Binding.Loc)
			if !b.Mutable {
				panic(Error("E1303", "type", s.Binding.Loc, "%s is immutable", b.Name))
			}
			s.Binding.Type = b.Type
			s.Binding.Slot = b.Slot
			require(s.Value.Loc, c.expr(s.Value, false), b.Type)
		case "assert":
			c.clause(Clause{s.ID, s.Loc, s.Value})
		case "return":
			if c.f.Test {
				panic(Error("E1304", "type", s.Loc, "a test cannot return a value"))
			}
			require(s.Value.Loc, c.expr(s.Value, false), c.f.Return)
			stops = true
		case "show":
			if !c.f.Task {
				panic(Error("E1400", "effect", s.Loc, "show requires a task"))
			}
			require(s.Value.Loc, c.expr(s.Value, false), Text)
		case "if":
			require(s.Value.Loc, c.expr(s.Value, false), Bool)
			a, b := c.block(s.Then), c.block(s.Else)
			stops = a && b
		case "for":
			t := c.expr(s.Value, false)
			if t == Text || t.Item() == "" {
				panic(Error("E1323", "type", s.Value.Loc, "for expects a List, found %s", t))
			}
			if len(c.f.Slots)+3 > MaxSlots {
				panic(Error("E1204", "names", s.Binding.Loc, "traversal requires three local slots"))
			}
			loop := s.Traversal
			loop.Snapshot = len(c.f.Slots)
			c.f.Slots = append(c.f.Slots, t)
			index := &loop.Position
			if index.Name != "" {
				c.bind(index)
			} else {
				index.Slot = len(c.f.Slots)
				c.f.Slots = append(c.f.Slots, Int)
			}
			for _, r := range s.Invariants {
				c.clause(r)
			}
			s.Binding.Type = t.Item()
			c.bind(&s.Binding)
			c.loopBody(s)
			delete(c.names, s.Binding.Name)
			if index.Name != "" {
				delete(c.names, index.Name)
			}
		case "while":
			require(s.Value.Loc, c.expr(s.Value, false), Bool)
			for _, r := range s.Invariants {
				c.clause(r)
			}
			if s.Decreases != nil {
				require(s.Decreases.Loc, c.expr(s.Decreases, true), Int)
			}
			c.loopBody(s)
		case "break", "continue":
			if c.loops == 0 {
				panic(Error("E1324", "type", s.Loc, "%s requires an enclosing loop in this function", s.Op))
			}
			stops = true
		}
	}
	for _, name := range locals {
		delete(c.names, name)
	}
	return stops
}

func (c *checker) expr(e *Expr, pure bool) Type {
	if e.Op == "match" {
		return c.checkMatch(e, pure)
	}
	for _, a := range e.Args {
		c.expr(a, pure)
	}
	switch e.Op {
	case "int":
		e.Type = Int
	case "text":
		e.Type = Text
	case "bool":
		e.Type = Bool
	case "name":
		b := c.lookup(e.Value, e.NameLoc)
		e.Slot = b.Slot
		e.Type = b.Type
	case "record":
		c.checkRecord(e)
	case "wrap", "unwrap":
		c.checkRole(e)
	case "admit":
		c.checkAdmit(e)
	case "collect", "gather":
		c.checkCollect(e)
	case "fold":
		c.checkFold(e)
	case "field":
		e.Slot, e.Type = c.project(e.Args[0].Type, e.Value, e.NameLoc)
	case "list":
		e.Type = List(e.Args[0].Type)
		if !e.Args[0].Type.ListElement() {
			panic(Error("E1305", "type", e.Loc, "list elements must be scalars, distinct integers or records"))
		}
		for _, x := range e.Args {
			require(x.Loc, x.Type, e.Args[0].Type)
		}
	case "index":
		e.Type = e.Args[0].Type.Item()
		if e.Type == "" {
			panic(Error("E1306", "type", e.Loc, "indexing requires List or Text"))
		}
		require(e.Args[1].Loc, e.Args[1].Type, Int)
	case "call":
		e.Type = c.call(e, pure)
	case "neg", "!":
		e.Type = Int
		if e.Op == "!" {
			e.Type = Bool
		}
		require(e.Args[0].Loc, e.Args[0].Type, e.Type)
	default:
		a, b := e.Args[0], e.Args[1]
		require(b.Loc, b.Type, a.Type)
		switch e.Op {
		case "&&", "||":
			require(a.Loc, a.Type, Bool)
			e.Type = Bool
		case "==", "!=":
			if !a.Type.Scalar() && !(c.roleLaw && a.Type.openRole()) {
				panic(Error("E1307", "type", e.Loc, "equality unavailable for %s", a.Type).Suggest("Use scalar values. Opaque T and its matching list/result shapes may only be compared in generic ensures."))
			}
			e.Type = Bool
		case "<", "<=", ">", ">=":
			require(a.Loc, a.Type, Int)
			e.Type = Bool
		default:
			if e.Op == "+" && a.Type == Text {
				e.Type = Text
			} else {
				require(a.Loc, a.Type, Int)
				e.Type = Int
			}
		}
	}
	return e.Type
}
func (c *checker) call(e *Expr, pure bool) Type {
	count := func(n int) {
		if len(e.Args) != n {
			panic(Error("E1308", "type", e.Loc, "%s takes %d arguments, got %d", e.Value, n, len(e.Args)))
		}
	}
	builtinCount := func(n int) {
		count(n)
		if len(e.Labels) > 0 {
			panic(Error("E1333", "type", e.Labels[0].Loc, "builtin %s has no declared argument labels", e.Value))
		}
	}
	// Preserve existing declarations and effect checks, even in linked modules.
	if sig, ok := extensions[e.Value]; ok {
		key := e.Value
		if c.f.Module != "" {
			key = c.f.Module + "." + key
		}
		if c.p.ByName[key] == nil {
			builtinCount(len(sig.args))
			if payload := e.Args[0].Type.Payload(); payload != "" && (e.Value == "isOk" || e.Value == "errorCode" || e.Value == "valueOr") {
				e.Value = "$" + e.Value
				if e.Value == "$valueOr" {
					require(e.Args[1].Loc, e.Args[1].Type, payload)
					return payload
				}
				return sig.out
			}
			for i, arg := range e.Args {
				require(arg.Loc, arg.Type, sig.args[i])
			}
			e.Value = "$" + e.Value
			return sig.out
		}
	}
	switch e.Value {
	case "len":
		builtinCount(1)
		if e.Args[0].Type.Item() == "" {
			panic(Error("E1309", "type", e.Loc, "len requires Text or a List"))
		}
		return Int
	case "text":
		builtinCount(1)
		if !e.Args[0].Type.Scalar() {
			panic(Error("E1310", "type", e.Loc, "text requires a scalar"))
		}
		return Text
	case "push":
		builtinCount(2)
		a, b := e.Args[0], e.Args[1]
		if a.Type.Scalar() || a.Type.Item() == "" {
			panic(Error("E1311", "type", a.Loc, "push requires a List"))
		}
		require(b.Loc, b.Type, a.Type.Item())
		return a.Type
	}
	if !strings.Contains(e.Value, ".") && c.f.Module != "" {
		e.Value = c.f.Module + "." + e.Value
	}
	f := c.p.ByName[e.Value]
	if f == nil || f.Test {
		panic(Error("E1207", "names", e.NameLoc, "unknown function %s", e.Value).Suggest("Use module.function for a qualified call."))
	}
	if f.Task && (!c.f.Task || pure) {
		panic(Error("E1401", "effect", e.Loc, "task %s is forbidden in a pure context", e.Value).Suggest("Keep the calculation pure and move the task call outside the pure expression."))
	}
	count(len(f.Params))
	c.checkLabels(e, f)
	if f.Generic() {
		return c.roleCall(e, f)
	}
	for i, b := range f.Params {
		require(e.Args[i].Loc, e.Args[i].Type, b.Type)
	}
	c.functionRef(e.NameLoc, f)
	return f.Return
}
