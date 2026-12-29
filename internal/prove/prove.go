// Package prove proposes a complete finite table using the reference interpreter.
// A successful public result requires acceptance by the separate kernel.
package prove

import (
	"fmt"
	"strings"

	"github.com/Zeruik/eidra-lang/internal/core"
	"github.com/Zeruik/eidra-lang/internal/kernel"
	"github.com/Zeruik/eidra-lang/internal/ref"
	"github.com/Zeruik/eidra-lang/internal/value"
	"github.com/Zeruik/eidra-lang/internal/witness"
)

func validLiteral(code string) bool {
	if len(code) < 1 || len(code) > 32 {
		return false
	}
	for i, c := range code {
		if c >= 'a' && c <= 'z' {
			continue
		}
		if i == 0 || !(c == '_' || c >= '0' && c <= '9') {
			return false
		}
	}
	return true
}

type Failure struct {
	Inputs map[string]any `json:"inputs"`
	Call   string         `json:"call"`
}

// Coverage partitions the full caller domain only after independent acceptance.
type Coverage struct {
	Excluded int `json:"excluded"`
	Bypassed int `json:"bypassed"`
	Called   int `json:"called"`
}
type Report struct {
	ReplayModule, ReplayCall string            `json:"-"`
	Selector                 *witness.Selector `json:"selector,omitempty"`
	Coverage                 *Coverage         `json:"coverage,omitempty"`
	nodes                    int
	rows                     []string
	Dependency               *witness.Dependency `json:"dependency,omitempty"`
	Function                 string              `json:"function"`
	Status                   string              `json:"status"`
	Rule                     string              `json:"rule"`
	Size                     int                 `json:"domainSize"`
	Checked                  int                 `json:"visited"`
	Accepted                 int                 `json:"admissible"`
	Obligations              []string            `json:"obligations,omitempty"`
	Counterexample           *Failure            `json:"counterexample,omitempty"`
	ReceiptDigest            string              `json:"receiptSha256,omitempty"`
	Receipt                  []byte              `json:"-"`
	Diagnostic               *core.Diagnostic    `json:"diagnostic,omitempty"`
}

func (r Report) unknown(loc core.Span, reason string) Report {
	r.Status = "proof_unknown"
	r.Diagnostic = core.Error("E4000", "verify", loc, "%s", reason)
	return r
}
func Select(p *core.Program, name string) (string, *core.Diagnostic) {
	if name != "" {
		if p.ByName[name] == nil {
			return "", core.Error("E4001", "verify", core.Span{}, "unknown verification target")
		}
		return name, nil
	}
	for _, f := range p.Functions {
		if len(f.Ensures) > 0 {
			if name != "" {
				return "", core.Error("E4001", "verify", core.Span{}, "multiple targets").Suggest("Select one contract with --function NAME.")
			}
			name = f.Key()
		}
	}
	if name == "" {
		return "", core.Error("E4001", "verify", core.Span{}, "no function with an ensures clause")
	}
	return name, nil
}
func Verify(p *core.Program, name string) Report {
	r := Report{Function: name, Status: "proof_unknown", Rule: witness.Rule}
	target, d := Select(p, name)
	if d != nil {
		r.Diagnostic = d
		return r
	}
	r.Function = target
	f := p.ByName[target]
	if f.Generic() {
		return verifySelector(p, f, r)
	}
	tagged := f.Return == core.IntResult
	if tagged {
		r.Rule = witness.OutcomeRule
	}
	var consumer *core.Expr
	var guard *core.Stmt
	if !tagged && f.FirstMatch.End != 0 {
		// A built-in constructor is not a named policy. Preserve the original
		// first-match diagnostic for unsupported forms and earlier contracts.
		tail := f.Body
		if len(tail) == 2 && tail[0].Op == "if" && len(tail[0].Else) == 0 && len(tail[0].Then) == 1 && tail[0].Then[0].Op == "return" {
			guard = tail[0]
			tail = tail[1:]
		}
		if len(tail) == 1 && tail[0].Op == "return" {
			x := tail[0].Value
			if x.Op == "match" && x.NameLoc == f.FirstMatch && x.Args[0].Op == "call" && p.ByName[x.Args[0].Value] != nil {
				consumer = x
				r.Rule = witness.ConsumerRule
				if guard != nil {
					r.Rule = witness.GuardedRule
				}
			}
		}
		if consumer == nil {
			return r.unknown(f.FirstMatch, "match is outside "+witness.Rule+" even on an unreachable path. Use a direct return match on an eligible policy call.")
		}
	}
	if f.Task || f.Test || len(f.Ensures) == 0 || !(tagged || f.Return == core.Int || f.Return == core.Bool) {
		return r.unknown(f.NameLoc, "need a pure Int, Bool or IntResult function with ensures")
	}
	total := 1
	widths := make([]int, len(f.Params))
	for i, b := range f.Params {
		width := 2
		if b.Type == core.Int && b.Range != nil {
			// Unsigned subtraction is exact modulo 2^64. Check before adding one.
			delta := uint64(b.Range.Hi) - uint64(b.Range.Lo)
			if delta >= witness.MaxCases {
				return r.unknown(b.Loc, "interval exceeds finite profile")
			}
			width = int(delta) + 1
			r.Obligations = append(r.Obligations, f.Obligation("domain."+b.Name))
		} else if b.Type != core.Bool {
			return r.unknown(b.Loc, "parameters must be Bool or bounded Int")
		}
		if width > witness.MaxCases/total {
			return r.unknown(b.Loc, "domain product exceeds finite profile")
		}
		widths[i] = width
		total *= width
	}
	r.Size = total
	work := 1
	var codeBinding *core.Binding
	var expr func(*core.Expr) bool
	expr = func(x *core.Expr) bool {
		work++
		if codeBinding != nil && (x.Op == "==" || x.Op == "!=") && x.Args[0].Type == core.Text {
			work += 2
			a, b := x.Args[0], x.Args[1]
			if a.Op == "text" {
				a, b = b, a
			}
			return a.Op == "name" && a.Slot == codeBinding.Slot && b.Op == "text" && validLiteral(b.Value)
		}
		if x.Op == "match" || x.Op == "call" || x.Op == "index" || x.Op == "list" || x.Type != core.Int && x.Type != core.Bool {
			return false
		}
		for _, a := range x.Args {
			if !expr(a) {
				return false
			}
		}
		return true
	}
	for group, cs := range [][]core.Clause{f.Requires, f.Ensures} {
		for _, cl := range cs {
			r.Obligations = append(r.Obligations, f.Obligation(cl.ID))
			if tagged && group == 1 {
				x := cl.Value
				if x.Op != "match" || x.Args[0].Op != "name" || x.Args[0].Value != "result" {
					return r.unknown(x.Loc, "each IntResult postcondition must match result directly")
				}
				work += 2
				if !expr(x.Args[1]) {
					return r.unknown(x.Args[1].Loc, "unsupported success predicate")
				}
				codeBinding = &x.Match.Err
				good := expr(x.Args[2])
				codeBinding = nil
				if !good {
					return r.unknown(x.Args[2].Loc, "unsupported error predicate. Compare the error binder to a literal code.")
				}
				continue
			}
			if !expr(cl.Value) {
				return r.unknown(cl.Loc, "unsupported expression in contract")
			}
		}
	}
	var body func([]*core.Stmt) *core.Stmt
	body = func(ss []*core.Stmt) *core.Stmt {
		for _, s := range ss {
			work++
			switch s.Op {
			case "let", "if", "return":
			case "assert":
				r.Obligations = append(r.Obligations, f.Obligation(s.ID))
			default:
				return s
			}
			if tagged && s.Op == "return" {
				x := s.Value
				if x.Op != "call" || len(x.Args) != 1 {
					return s
				}
				work++
				switch x.Value {
				case "$okInt":
					if !expr(x.Args[0]) {
						return s
					}
				case "$errInt":
					work++
					if x.Args[0].Op != "text" || !validLiteral(x.Args[0].Value) {
						return s
					}
				default:
					return s
				}
				continue
			}
			if !expr(s.Value) {
				return s
			}
			if x := body(s.Then); x != nil {
				return x
			}
			if x := body(s.Else); x != nil {
				return x
			}
		}
		return nil
	}
	var leaf *core.Func
	var rows []string
	if consumer != nil {
		if guard != nil {
			work += 2
			if !expr(guard.Value) || !expr(guard.Then[0].Value) {
				return r.unknown(guard.Loc, "guard and bypass must be scalar and call-free")
			}
		}
		call := consumer.Args[0]
		leaf = p.ByName[call.Value]
		if leaf == nil || leaf.Return != core.IntResult || leaf.Task || leaf.Test {
			return r.unknown(call.Loc, "match must consume a pure named IntResult policy")
		}
		work += 3 // return, match, call
		for _, arg := range call.Args {
			work++
			if arg.Op != "name" || arg.Slot < 0 || arg.Slot >= len(f.Params) {
				return r.unknown(arg.Loc, "forward a caller parameter directly")
			}
		}
		if !expr(consumer.Args[1]) {
			return r.unknown(consumer.Args[1].Loc, "unsupported success arm")
		}
		codeBinding = &consumer.Match.Err
		if !expr(consumer.Args[2]) {
			return r.unknown(consumer.Args[2].Loc, "unsupported error arm")
		}
		// An IntResult target cannot itself be a scalar consumer.
		child := Verify(p, leaf.Key())
		if child.Status != "proved-in-subset" || child.Rule != witness.OutcomeRule {
			return r.unknown(call.Loc, "verify "+leaf.Key()+" separately before verifying its consumer")
		}
		rows = child.rows
		if work+child.nodes > (witness.MaxWork-child.nodes*child.Size)/total {
			return r.unknown(call.Loc, "combined policy and consumer work limit exceeded")
		}
		r.Dependency = &witness.Dependency{Function: leaf.Key(), ReceiptDigest: child.ReceiptDigest}
	} else if s := body(f.Body); s != nil {
		return r.unknown(s.Loc, "unsupported statement or expression in finite profile")
	}
	if work > witness.MaxWork/total {
		return r.unknown(f.NameLoc, "finite replay work limit exceeded")
	}
	r.nodes = work
	rec := witness.Receipt{
		Dependency: r.Dependency,
		Schema:     witness.Schema, Rule: r.Rule, Edition: core.Edition, Source: core.Digest(p.Source),
		Function: f.Key(), Obligations: r.Obligations, Size: total,
	}
	successes := 0
	var usedOK, usedError, bypass bool
	args := make([]value.Value, len(f.Params))
	for row := 0; row < total; row++ {
		k := row
		for j := len(args) - 1; j >= 0; j-- {
			v := k % widths[j]
			k /= widths[j]
			if f.Params[j].Type == core.Bool {
				args[j] = value.Bool(v == 1)
			} else {
				args[j] = value.Int(f.Params[j].Range.Lo + int64(v))
			}
		}
		res, excluded, called := ref.TraceTrial(p, target, args, core.MaxSteps)
		r.Checked++
		if res.Err != nil {
			if res.Err.Phase == "limit" {
				return r.unknown(res.Err.Span, "producer resource limit")
			}
			r.Diagnostic = res.Err
			r.Status = "counterexample"
			inputs := make(map[string]any)
			var literals []string
			for j, arg := range args {
				inputs[f.Params[j].Name] = arg.Data()
				literals = append(literals, arg.String())
			}
			r.Counterexample = &Failure{inputs, fmt.Sprintf("%s(%s)", target, strings.Join(literals, ", "))}
			return r
		}
		if excluded {
			if consumer != nil {
				r.Dependency.Indices = append(r.Dependency.Indices, -1)
			}
			rec.Rows = append(rec.Rows, "-")
			continue
		}
		if guard != nil && !called {
			bypass = true
			r.Dependency.Indices = append(r.Dependency.Indices, -2)
		} else if consumer != nil {
			idx := 0
			for j, arg := range consumer.Args[0].Args {
				v := args[arg.Slot]
				if bound := leaf.Params[j].Range; bound != nil {
					if v.I < bound.Lo || v.I > bound.Hi {
						return r.unknown(arg.Loc, "policy row out of range")
					}
					idx = idx*int(bound.Hi-bound.Lo+1) + int(v.I-bound.Lo)
				} else {
					idx *= 2
					if v.B {
						idx++
					}
				}
			}
			switch {
			case strings.HasPrefix(rows[idx], "ok("):
				usedOK = true
			case strings.HasPrefix(rows[idx], "error("):
				usedError = true
			default:
				return r.unknown(consumer.Loc, "no matching admitted policy row")
			}
			r.Dependency.Indices = append(r.Dependency.Indices, idx)
		}
		if tagged && res.Value.B {
			successes++
		}
		rec.Rows = append(rec.Rows, res.Value.String())
		r.Accepted++
	}
	if r.Accepted == 0 {
		return r.unknown(f.NameLoc, "no input satisfies the preconditions")
	}
	if tagged && (successes == 0 || successes == r.Accepted) {
		return r.unknown(f.NameLoc, "finite-int-result/1 needs both success and error among admitted inputs")
	}
	if guard != nil && !bypass {
		return r.unknown(guard.Loc, "no admitted bypass")
	}
	if consumer != nil && !(usedOK && usedError) {
		return r.unknown(consumer.Loc, "caller must reach both policy outcomes")
	}
	rec.Accepted = r.Accepted
	raw := rec.Bytes()
	if _, d := kernel.Verify(p.Source, target, raw); d != nil {
		r.Diagnostic = d
		return r
	}
	if guard != nil {
		c := &Coverage{}
		for _, index := range rec.Dependency.Indices {
			switch index {
			case -1:
				c.Excluded++
			case -2:
				c.Bypassed++
			default:
				c.Called++
			}
		}
		r.Coverage = c
	}
	r.rows = rec.Rows
	r.Receipt = raw
	r.ReceiptDigest = core.Digest(string(raw))
	r.Status = "proved-in-subset"
	return r
}
