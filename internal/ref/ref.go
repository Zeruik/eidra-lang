// Package ref interprets typed syntax directly, without a lowering pass.
package ref

import (
	"strconv"

	"github.com/Zeruik/eidra-lang/internal/core"
	"github.com/Zeruik/eidra-lang/internal/value"
)

type frame struct {
	called *bool
	p      *core.Program
	f      *core.Func
	b      *value.Budget
	slots  []value.Value
	result value.Value
}

func Run(p *core.Program, name string, args []value.Value, fuel int) value.Result {
	return value.Run(fuel, func(b *value.Budget) value.Value { return call(p, b, name, args, false, nil) })
}

// Trial excludes an input only when the function's own precondition returns false.
// A trap in a precondition or a nested call is an error, never an exclusion.
func Trial(p *core.Program, name string, args []value.Value, fuel int) (value.Result, bool) {
	r, excluded, _ := TraceTrial(p, name, args, fuel)
	return r, excluded
}

// TraceTrial reports whether the target invoked a user function directly.
func TraceTrial(p *core.Program, name string, args []value.Value, fuel int) (value.Result, bool, bool) {
	var t trialTrace
	r := value.Run(fuel, func(b *value.Budget) value.Value { return call(p, b, name, args, true, &t) })
	return r, t.excluded, t.called
}

type trialTrace struct{ excluded, called bool }

func call(p *core.Program, b *value.Budget, name string, args []value.Value, trial bool, trace *trialTrace) value.Value {
	f := p.ByName[name]
	if f == nil || len(args) != len(f.Params) {
		panic(core.Error("E2203", "runtime", core.Span{}, "invalid entry or argument count"))
	}
	b.Enter(f.NameLoc, len(f.Slots))
	defer b.Leave()
	fr := frame{p: p, b: b, f: f, slots: make([]value.Value, len(f.Slots))}
	if trace != nil {
		fr.called = &trace.called
	}
	for i, param := range f.Params {
		if args[i].T != param.Type.Representation() {
			panic(core.Error("E2204", "runtime", param.Loc, "argument type mismatch"))
		}
		value.CheckRange(f.Obligation("domain."+param.Name), param.Range, args[i], param.Loc)
		fr.slots[i] = args[i]
	}
	for _, c := range f.Requires {
		v := fr.eval(c.Value)
		if trial && !v.B {
			trace.excluded = true
			return value.Value{}
		}
		value.Check("requires", f.Obligation(c.ID), v, c.Loc)
	}
	fr.body(f.Body)
	for _, c := range f.Ensures {
		value.Check("ensures", f.Obligation(c.ID), fr.eval(c.Value), c.Loc)
	}
	return fr.result
}

type flow uint8

const (
	fall flow = iota
	returned
	stopped
	skipped
)

func (fr *frame) invariants(s *core.Stmt) {
	for _, c := range s.Invariants {
		value.Check("invariant", fr.f.Obligation(c.ID), fr.eval(c.Value), c.Loc)
	}
}
func (fr *frame) body(ss []*core.Stmt) flow {
	for _, s := range ss {
		fr.b.Tick(s.Loc)
		switch s.Op {
		case "let", "var", "set":
			fr.slots[s.Binding.Slot] = fr.eval(s.Value)
		case "assert":
			value.Check("assert", fr.f.Obligation(s.ID), fr.eval(s.Value), s.Loc)
		case "try":
			input := fr.eval(s.Value)
			if !input.B {
				fr.result = fr.b.Outcome(s.Loc, fr.f.Return.Representation(), false, value.Text(input.S))
				return returned
			}
			fr.slots[s.Binding.Slot] = input.Payload()
		case "succeed", "fail":
			fr.result = fr.b.Outcome(s.Loc, fr.f.Return.Representation(), s.Op == "succeed", fr.eval(s.Value))
			return returned
		case "return":
			fr.result = fr.eval(s.Value)
			return returned
		case "break":
			return stopped
		case "continue":
			return skipped
		case "show":
			fr.b.Show(s.Loc, fr.eval(s.Value).S)
		case "if":
			branch := s.Else
			if fr.eval(s.Value).B {
				branch = s.Then
			}
			if f := fr.body(branch); f != fall {
				return f
			}
		case "for":
			rows := fr.eval(s.Value).L
			for pos := 0; ; pos++ {
				fr.b.Tick(s.Loc)
				fr.slots[s.Traversal.Position.Slot] = value.Int(int64(pos))
				fr.invariants(s)
				if pos == len(rows) {
					break
				}
				fr.slots[s.Binding.Slot] = rows[pos]
				f := fr.body(s.Then)
				if f == returned {
					return f
				}
				if f == stopped {
					fr.b.Tick(s.Loc)
					fr.slots[s.Traversal.Position.Slot] = value.Int(int64(pos + 1))
					fr.invariants(s)
					break
				}
			}
		case "while":
			prev := int64(-1)
			for {
				fr.invariants(s)
				if !fr.eval(s.Value).B {
					break
				}
				if e := s.Decreases; e != nil {
					value.Decrease(e.Loc, fr.f.Obligation("decreases"), &prev, fr.eval(e).I)
				}
				f := fr.body(s.Then)
				if f == returned {
					return f
				}
				if f == stopped {
					fr.invariants(s)
					break
				}
			}
		default:
			panic("bad statement")
		}
	}
	return fall
}

func (fr *frame) eval(e *core.Expr) value.Value {
	fr.b.Tick(e.Loc)
	switch e.Op {
	case "wrap", "unwrap":
		return fr.eval(e.Args[0])
	case "int", "bool", "text":
		return value.Literal(e.Type, e.Value)
	case "name":
		if e.Slot < 0 {
			return fr.result
		}
		return fr.slots[e.Slot]
	case "match":
		input := fr.eval(e.Args[0])
		if input.B {
			fr.slots[e.Match.OK.Slot] = input.Payload()
			return fr.eval(e.Args[1])
		}
		fr.slots[e.Match.Err.Slot] = value.Text(input.S)
		return fr.eval(e.Args[2])
	case "collect", "gather":
		return fr.collect(e)
	case "fold":
		return fr.fold(e)
	case "field":
		return fr.eval(e.Args[0]).L[e.Slot]
	case "record", "list", "call", "admit":
		args := make([]value.Value, len(e.Args))
		for i, x := range e.Args {
			args[i] = fr.eval(x)
		}
		if e.Op == "record" {
			return fr.b.Record(e.Loc, e.Type.Representation(), e.Value, args)
		}
		if e.Op == "list" {
			return fr.b.List(e.Loc, e.Type.Representation(), args)
		}
		if e.Op == "admit" {
			for i, param := range fr.p.ByName[e.Value].Params {
				fr.b.Tick(e.Loc)
				if r := param.Range; r != nil && (args[i].I < r.Lo || args[i].I > r.Hi) {
					return fr.b.Outcome(e.Loc, e.Type.Representation(), false, value.Text("domain_"+strconv.Itoa(i+1)))
				}
			}
			if fr.called != nil {
				*fr.called = true
			}
			out := call(fr.p, fr.b, e.Value, args, false, nil)
			return fr.b.Outcome(e.Loc, e.Type.Representation(), true, out)
		}
		if core.Builtin(e.Value) {
			return fr.b.Builtin(e.Loc, e.Value, args)
		}
		if fr.called != nil {
			*fr.called = true
		}
		return call(fr.p, fr.b, e.Value, args, false, nil)
	case "neg", "!":
		return value.Unary(e.Loc, e.Op, fr.eval(e.Args[0]))
	default:
		a := fr.eval(e.Args[0])
		if (e.Op == "&&" && !a.B) || (e.Op == "||" && a.B) {
			return a
		}
		return fr.b.Binary(e.Loc, e.Op, a, fr.eval(e.Args[1]))
	}
}
