// Package ir lowers edition 1 trees to a typed, symbolic stack IR.
// The IR owns all control flow, including short circuit and postcondition joins.
package ir

import "github.com/Zeruik/eidra-lang/internal/core"

const Version = 1

type Module struct {
	Version   int        `json:"ir"`
	Edition   int        `json:"edition"`
	Digest    string     `json:"sourceSha256"`
	Functions []Function `json:"functions"`
}
type Function struct {
	Name     string        `json:"name"`
	Loc      core.Span     `json:"span"`
	Params   []Parameter   `json:"params,omitempty"`
	Slots    []core.Type   `json:"slots,omitempty"`
	Result   core.Type     `json:"result,omitempty"`
	IsTask   bool          `json:"task,omitempty"`
	IsTest   bool          `json:"test,omitempty"`
	Measures int           `json:"measures,omitempty"`
	Code     []Instruction `json:"code"`
}
type Parameter struct {
	Name  string       `json:"name"`
	Range *core.Domain `json:"range,omitempty"`
	Loc   core.Span    `json:"span"`
}
type Fold struct {
	Init      string `json:"init"`
	Step      string `json:"step"`
	StateSlot int    `json:"stateSlot"`
}
type Collection struct {
	Gather bool   `json:"gather,omitempty"`
	Mapper string `json:"mapper"`
	Keep   string `json:"keep,omitempty"`
}
type Instruction struct {
	Collect *Collection `json:"collect,omitempty"`
	Fold    *Fold       `json:"fold,omitempty"`
	Op      string      `json:"op"`
	Type    core.Type   `json:"type,omitempty"`
	N       int         `json:"n,omitempty"`
	Text    string      `json:"text,omitempty"`
	Loc     core.Span   `json:"span"`
}
type destinations struct{ next, stop int }
type builder struct {
	loop         *destinations
	f            *Function
	labels, exit int
}

func Lower(p *core.Program) Module {
	m := Module{Version: Version, Edition: core.Edition, Digest: core.Digest(p.Source)}
	for _, fn := range p.Functions {
		f := Function{Name: fn.Key(), Loc: fn.NameLoc, Slots: append([]core.Type(nil), fn.Slots...), Result: fn.Return.Representation(), IsTask: fn.Task, IsTest: fn.Test}
		for i, t := range f.Slots {
			f.Slots[i] = t.Representation()
		}
		for _, param := range fn.Params {
			f.Params = append(f.Params, Parameter{param.Name, param.Range, param.Loc})
		}
		b := builder{f: &f}
		b.exit = b.label()
		for _, r := range fn.Requires {
			b.contract("requires", r)
		}
		b.body(fn.Body)
		b.mark(b.exit, fn.NameLoc)
		for _, r := range fn.Ensures {
			b.contract("ensures", r)
		}
		b.add("finish", fn.Return, 0, "", fn.NameLoc)
		m.Functions = append(m.Functions, f)
	}
	return m
}
func (b *builder) label() int               { b.labels++; return b.labels }
func (b *builder) mark(id int, s core.Span) { b.add("label", "", id, "", s) }
func (b *builder) add(op string, t core.Type, n int, text string, loc core.Span) {
	b.f.Code = append(b.f.Code, Instruction{Op: op, Type: t.Representation(), N: n, Text: text, Loc: loc})
}
func (b *builder) contract(kind string, r core.Clause) {
	b.expr(r.Value)
	b.add(kind, core.Bool, 0, b.f.Name+"#"+r.ID, r.Loc)
}
func (b *builder) finishResult(op string, at core.Span) {
	b.add("builtin", b.f.Result, 1, op, at)
	b.add("save", b.f.Result, 0, "", at)
	b.add("jump", "", b.exit, "", at)
}
func (b *builder) advance(pos int, at core.Span) {
	b.add("load", core.Int, pos, "", at)
	b.add("literal", core.Int, 0, "1", at)
	b.add("binary", core.Int, 0, "+", at)
	b.add("store", core.Int, pos, "", at)
}

// Allocate labels on demand to preserve existing instruction streams.
func (b *builder) iteration(s *core.Stmt, head, end int) {
	outer := b.loop
	targets := destinations{}
	if s.Op == "while" {
		targets.next = head
	}
	b.loop = &targets
	b.body(s.Then)
	b.loop = outer
	if s.Op == "for" {
		if targets.next != 0 {
			b.mark(targets.next, s.Loc)
		}
		b.advance(s.Traversal.Position.Slot, s.Loc)
	}
	b.add("jump", "", head, "", s.Loc)
	if targets.stop != 0 {
		b.mark(targets.stop, s.Loc)
		if s.Op == "for" {
			b.advance(s.Traversal.Position.Slot, s.Loc)
			b.add("tick", "", 0, "", s.Loc)
		}
		for _, c := range s.Invariants {
			b.contract("invariant", c)
		}
	}
	b.mark(end, s.Loc)
}
func (b *builder) body(ss []*core.Stmt) {
	for _, s := range ss {
		b.add("tick", "", 0, "", s.Loc)
		switch s.Op {
		case "let", "var", "set":
			b.expr(s.Value)
			b.add("store", s.Binding.Type, s.Binding.Slot, "", s.Loc)
		case "try", "succeed", "fail":
			b.expr(s.Value)
			if s.Op == "try" {
				failure, success := b.label(), b.label()
				b.add("branchErr", s.Value.Type, failure, "", s.Loc)
				b.add("store", s.Binding.Type, s.Binding.Slot, "", s.Binding.Loc)
				b.add("jump", "", success, "", s.Loc)
				b.mark(failure, s.Loc)
				b.finishResult("$fail", s.Loc)
				b.mark(success, s.Loc)
			} else {
				b.finishResult("$"+s.Op, s.Loc)
			}
		case "return":
			b.expr(s.Value)
			b.add("save", s.Value.Type, 0, "", s.Loc)
			b.add("jump", "", b.exit, "", s.Loc)
		case "assert":
			b.contract("assert", core.Clause{ID: s.ID, Loc: s.Loc, Value: s.Value})
		case "show":
			b.expr(s.Value)
			b.add("show", core.Text, 0, "", s.Loc)
		case "if":
			no, done := b.label(), b.label()
			b.expr(s.Value)
			b.add("branchFalse", core.Bool, no, "", s.Loc)
			b.body(s.Then)
			b.add("jump", "", done, "", s.Loc)
			b.mark(no, s.Loc)
			b.body(s.Else)
			b.mark(done, s.Loc)
		case "break", "continue":
			target := &b.loop.stop
			if s.Op == "continue" {
				target = &b.loop.next
			}
			if *target == 0 {
				*target = b.label()
			}
			b.add("jump", "", *target, "", s.Loc)
		case "for":
			head, end := b.label(), b.label()
			src, pos := s.Traversal.Snapshot, s.Traversal.Position.Slot
			t, at := s.Value.Type, s.Loc
			b.expr(s.Value)
			b.add("store", t, src, "", at)
			b.add("literal", core.Int, 0, "0", at)
			b.add("store", core.Int, pos, "", at)
			b.mark(head, at)
			b.add("tick", "", 0, "", at)
			for _, c := range s.Invariants {
				b.contract("invariant", c)
			}
			b.add("load", core.Int, pos, "", at)
			b.add("load", t, src, "", at)
			b.add("builtin", core.Int, 1, "len", at)
			b.add("binary", core.Bool, 0, "<", at)
			b.add("branchFalse", core.Bool, end, "", at)
			b.add("load", t, src, "", at)
			b.add("load", core.Int, pos, "", at)
			b.add("binary", s.Binding.Type, 0, "index", at)
			b.add("store", s.Binding.Type, s.Binding.Slot, "", at)
			b.iteration(s, head, end)
		case "while":
			head, end := b.label(), b.label()
			measure := b.f.Measures
			if s.Decreases != nil {
				b.f.Measures++
				b.add("reset", core.Int, measure, "", s.Loc)
			}
			b.mark(head, s.Loc)
			for _, c := range s.Invariants {
				b.contract("invariant", c)
			}
			b.expr(s.Value)
			b.add("branchFalse", core.Bool, end, "", s.Loc)
			if e := s.Decreases; e != nil {
				b.expr(e)
				b.add("decrease", core.Int, measure, b.f.Name+"#decreases", e.Loc)
			}
			b.iteration(s, head, end)
		default:
			panic("unhandled statement")
		}
	}
}
func (b *builder) expr(e *core.Expr) {
	b.add("tick", "", 0, "", e.Loc)
	switch e.Op {
	case "wrap", "unwrap":
		b.expr(e.Args[0])
	case "int", "text", "bool":
		b.add("literal", e.Type, 0, e.Value, e.Loc)
	case "name":
		if e.Slot == -1 {
			b.add("result", e.Type, 0, "", e.Loc)
		} else {
			b.add("load", e.Type, e.Slot, "", e.Loc)
		}
	case "match":
		failure, join := b.label(), b.label()
		b.expr(e.Args[0])
		b.add("branchErr", e.Args[0].Type, failure, "", e.Loc)
		b.add("store", e.Match.OK.Type, e.Match.OK.Slot, "", e.Match.OK.Loc)
		b.expr(e.Args[1])
		b.add("jump", "", join, "", e.Loc)
		b.mark(failure, e.Loc)
		b.add("store", core.Text, e.Match.Err.Slot, "", e.Match.Err.Loc)
		b.expr(e.Args[2])
		b.mark(join, e.Loc)
	case "collect", "gather":
		b.expr(e.Args[0])
		plan := e.Collect
		b.f.Code = append(b.f.Code, Instruction{Op: "collect", Type: e.Type.Representation(), Loc: e.Loc, Collect: &Collection{Gather: e.Op == "gather", Mapper: plan.Mapper.Name, Keep: plan.Keep.Name}})
	case "fold":
		b.expr(e.Args[0])
		f := e.Fold
		b.f.Code = append(b.f.Code, Instruction{Op: "fold", Type: e.Type.Representation(), N: e.Slot, Text: e.Value, Loc: e.NameLoc, Fold: &Fold{Init: f.Init.Name, Step: f.Step.Name, StateSlot: f.StateSlot}})
	case "field":
		b.expr(e.Args[0])
		b.add("field", e.Type, e.Slot, e.Value, e.Loc)
	case "call", "admit", "list", "record":
		for _, a := range e.Args {
			b.expr(a)
		}
		kind := e.Op
		if kind == "call" && core.Builtin(e.Value) {
			kind = "builtin"
		}
		b.add(kind, e.Type, len(e.Args), e.Value, e.Loc)
	case "neg", "!":
		b.expr(e.Args[0])
		b.add("unary", e.Type, 0, e.Op, e.Loc)
	case "&&", "||":
		join := b.label()
		b.expr(e.Args[0])
		b.add("short", core.Bool, join, e.Op, e.Loc)
		b.expr(e.Args[1])
		b.mark(join, e.Loc)
	default:
		b.expr(e.Args[0])
		b.expr(e.Args[1])
		b.add("binary", e.Type, 0, e.Op, e.Loc)
	}
}
