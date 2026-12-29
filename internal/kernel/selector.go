package kernel

import (
	"github.com/Zeruik/eidra-lang/internal/core"
	"github.com/Zeruik/eidra-lang/internal/witness"
)

// SelectorProfile checks all paths before any trial. No execution or
// substitution decisions are exported to the reference producer.
func SelectorProfile(p *core.Program, f *core.Func) (string, *core.Diagnostic) {
	bad := func(loc core.Span, s string) (string, *core.Diagnostic) {
		return "", core.Error("E4000", "verify", loc, "role-polymorphic target outside %s: %s", witness.SelectorRule, s)
	}
	if !f.Generic() || f.Task || f.Test || f.Return != "Result<T>" || len(f.Params) < 2 || f.Params[0].Type != "Result<T>" || f.Params[1].Type != "Result<T>" {
		return bad(f.NameLoc, "need two Result<T> inputs and a Result<T> output")
	}
	if len(f.Params) > 10 {
		return bad(f.Params[10].Loc, "more than 4096 representative rows")
	}
	for _, b := range f.Params[2:] {
		if b.Type != core.Bool {
			return bad(b.Loc, "only Boolean flags may follow the two outcomes")
		}
	}
	if len(f.Requires) == 0 || len(f.Ensures) == 0 {
		return bad(f.NameLoc, "need both requires and ensures")
	}
	work := 32
	resultUsed := false
	var predicate func(*core.Expr) bool
	predicate = func(x *core.Expr) bool {
		work++
		switch x.Op {
		case "name":
			if x.Slot == -1 {
				resultUsed = true
			}
			return x.Type == core.Bool || x.Type == "Result<T>"
		case "bool":
			return true
		case "call":
			return x.Value == "$isOk" && x.Args[0].Op == "name" && predicate(x.Args[0])
		case "!", "&&", "||", "==", "!=":
			for _, arg := range x.Args {
				if !predicate(arg) {
					return false
				}
			}
			return true
		}
		return false
	}
	for _, group := range [][]core.Clause{f.Requires, f.Ensures} {
		for _, cl := range group {
			if !predicate(cl.Value) {
				return bad(cl.Loc, "unsupported predicate, use Boolean flags, isOk and exact outcomes")
			}
		}
	}
	if !resultUsed {
		return bad(f.NameLoc, "postconditions must mention result")
	}
	body := f.Body
	if len(body) > 0 && body[0].Op == "if" {
		g := body[0]
		if !predicate(g.Value) || len(g.Else) != 0 || len(g.Then) != 1 || g.Then[0].Op != "return" || g.Then[0].Value.Op != "name" {
			return bad(g.Loc, "guard must return an input directly")
		}
		body = body[1:]
	}
	if len(body) != 3 || body[0].Op != "try" || body[1].Op != "try" || body[2].Op != "succeed" {
		return bad(f.NameLoc, "expected two try bindings and a selector success")
	}
	a, b := body[0].Value, body[1].Value
	if a.Op != "name" || b.Op != "name" || a.Slot == b.Slot {
		return bad(body[1].Loc, "read each input exactly once")
	}
	x := body[2].Value
	if x.Op != "call" || len(x.Args) != 2 || x.Args[0].Op != "name" || x.Args[1].Op != "name" || x.Args[0].Slot == x.Args[1].Slot {
		return bad(x.Loc, "pass both bindings to one selector")
	}
	h := p.ByName[x.Value]
	if h == nil || !h.Generic() || h.Task || h.Test || len(h.Params) != 2 || h.Params[0].Type != "T" || h.Params[1].Type != "T" || h.Return != "T" || len(h.Requires)+len(h.Ensures) != 0 || len(h.Body) != 1 || h.Body[0].Op != "return" || h.Body[0].Value.Op != "name" {
		return bad(x.Loc, "helper must only return one of two opaque parameters")
	}
	if work > witness.MaxWork/(16<<(len(f.Params)-2)) {
		return bad(f.NameLoc, "representative work budget exceeded")
	}
	return h.Key(), nil
}

// Outcomes are four disjoint tokens. No concrete runtime values or calls.
type selectorRow struct {
	input  [2]int
	flags  []bool
	result int
}

func (r selectorRow) outcome(x *core.Expr) int {
	if x.Slot == -1 {
		return r.result
	}
	return r.input[x.Slot]
}
func (r selectorRow) test(x *core.Expr) bool {
	switch x.Op {
	case "name":
		return r.flags[x.Slot-2]
	case "bool":
		return x.Value == "true"
	case "call":
		return r.outcome(x.Args[0]) < 2
	case "!":
		return !r.test(x.Args[0])
	case "&&":
		return r.test(x.Args[0]) && r.test(x.Args[1])
	case "||":
		return r.test(x.Args[0]) || r.test(x.Args[1])
	case "==", "!=":
		a, b := x.Args[0], x.Args[1]
		if a.Type == core.Bool {
			return (r.test(a) == r.test(b)) == (x.Op == "==")
		}
		return (r.outcome(a) == r.outcome(b)) == (x.Op == "==")
	}
	panic("unadmitted predicate")
}

// ConfirmSelectorFailure requires the same first failing row and obligation
// from an independent walk of the source. No receipt is issued on failure.
func ConfirmSelectorFailure(src, target string, row int, obligation string) bool {
	p, d := core.Analyze(src)
	if d != nil || p.ByName[target] == nil || obligation == "" {
		return false
	}
	var first int
	_, d = selectorTable(p, p.ByName[target], &first, nil)
	return d != nil && first == row && d.Obligation == obligation
}

func deriveSelector(p *core.Program, f *core.Func) (witness.Receipt, *core.Diagnostic) {
	return selectorTable(p, f, nil, nil)
}

// SelectorExclusions attributes each skipped representative to its first
// false precondition. Only complete tables have meaningful totals.
func SelectorExclusions(p *core.Program, f *core.Func) map[string]int {
	counts := map[string]int{}
	if _, d := selectorTable(p, f, nil, counts); d != nil {
		return nil
	}
	return counts
}

func selectorTable(p *core.Program, f *core.Func, firstFailure *int, excluded map[string]int) (witness.Receipt, *core.Diagnostic) {
	var empty witness.Receipt
	helper, d := SelectorProfile(p, f)
	if d != nil {
		return empty, invalid(d.Message)
	}
	tokens := []string{"ok(0)", "ok(1)", "error(a)", "error(b)"}
	flags := make([]bool, len(f.Params)-2)
	n := 1 << len(flags)
	rec := witness.Receipt{Schema: witness.Schema, Rule: witness.SelectorRule, Edition: core.Edition, Function: f.Key(), Source: core.Digest(p.Source), Size: 16 * n, Selector: &witness.Selector{Helper: helper, Alphabet: tokens}}
	for _, cs := range [][]core.Clause{f.Requires, f.Ensures} {
		for _, c := range cs {
			rec.Obligations = append(rec.Obligations, f.Obligation(c.ID))
		}
	}
	called, ok, failed := false, false, false
	for l := range tokens {
		for right := range tokens {
		rows:
			for mask := 0; mask < n; mask++ {
				for j := range flags {
					flags[j] = mask&(n>>(j+1)) != 0
				}
				r := selectorRow{input: [2]int{l, right}, flags: flags}
				for _, pre := range f.Requires {
					if !r.test(pre.Value) {
						if excluded != nil {
							excluded[f.Obligation(pre.ID)]++
						}
						rec.Rows = append(rec.Rows, "-")
						continue rows
					}
				}
				body := f.Body
				if body[0].Op == "if" && r.test(body[0].Value) {
					r.result = r.outcome(body[0].Then[0].Value)
				} else {
					tail := body[len(body)-3:]
					first, second := r.outcome(tail[0].Value), r.outcome(tail[1].Value)
					switch {
					case first >= 2:
						r.result = first
					case second >= 2:
						r.result = second
					default:
						called = true
						chosen := p.ByName[helper].Body[0].Value.Slot
						arg := tail[2].Value.Args[chosen]
						if arg.Slot == tail[0].Binding.Slot {
							r.result = first
						} else {
							r.result = second
						}
					}
				}
				for _, post := range f.Ensures {
					if !r.test(post.Value) {
						if firstFailure != nil {
							*firstFailure = len(rec.Rows)
						}
						return empty, invalid("selector postcondition failed: " + f.Obligation(post.ID)).For(f.Obligation(post.ID))
					}
				}
				rec.Accepted++
				ok = ok || r.result < 2
				failed = failed || r.result >= 2
				rec.Rows = append(rec.Rows, tokens[r.result])
			}
		}
	}
	if !ok || !failed || !called {
		return empty, invalid("incomplete selector coverage")
	}
	return rec, nil
}
