// Package kernel independently checks the scalar and tagged finite rules.
// It intentionally avoids value, ref, ir, bytecode, vm and prove.
package kernel

import (
	"bytes"
	"encoding/hex"
	"math/big"
	"strconv"

	"github.com/Zeruik/eidra-lang/internal/core"
	"github.com/Zeruik/eidra-lang/internal/witness"
)

func invalid(reason string) *core.Diagnostic {
	return core.Error("E4100", "audit", core.Span{}, "%s", reason)
}
func Verify(src, name string, raw []byte) (witness.Receipt, *core.Diagnostic) {
	p, d := core.Analyze(src)
	if d != nil {
		return witness.Receipt{}, d
	}
	rec, d := derive(p, name)
	if d != nil {
		return witness.Receipt{}, d.At(src)
	}
	expected := rec.Bytes()
	if !bytes.Equal(raw, expected) {
		// Never accept or decode a mismatched receipt. Only classify its bytes.
		pos := bytes.Index(expected, []byte(rec.Source))
		if pos >= 0 && len(raw) == len(expected) && bytes.Equal(raw[:pos], expected[:pos]) && bytes.Equal(raw[pos+64:], expected[pos+64:]) {
			if _, err := hex.DecodeString(string(raw[pos : pos+64])); err == nil {
				return witness.Receipt{}, core.Error("E4101", "audit", p.ByName[name].NameLoc, "only the source digest differs from the derived receipt").Suggest("Check the source revision and receipt integrity. Verify again to issue a new receipt.").At(src)
			}
		}
		return witness.Receipt{}, invalid("receipt differs from independently derived canonical rows")
	}
	return rec, nil
}

// All supported paths are checked before considering any input. An unsupported
// statement hidden behind a false guard cannot be smuggled into the fragment.
type audit struct {
	f               *core.Func
	env             map[string]scalar
	nodes           int
	ids             []string
	reason          string
	sawOK, sawError bool
	consumer        *consumption
	output          *policyTable
}

func (a *audit) exprOK(x *core.Expr) bool {
	if x == nil || (x.Type != core.Int && x.Type != core.Bool) {
		return false
	}
	a.nodes++
	if a.reason != "" && (x.Op == "==" || x.Op == "!=") && x.Args[0].Type == core.Text {
		a.nodes += 2
		for i, operand := range x.Args {
			if operand.Op == "name" && operand.Value == a.reason && codeLiteral(x.Args[1-i]) {
				return true
			}
		}
		return false
	}
	switch x.Op {
	case "int", "bool", "name", "neg", "!", "+", "-", "*", "/", "%", "==", "!=", "<", "<=", ">", ">=", "&&", "||":
	default:
		return false
	}
	for _, child := range x.Args {
		if !a.exprOK(child) {
			return false
		}
	}
	return true
}
func (a *audit) bodyOK(body []*core.Stmt) bool {
	for _, s := range body {
		a.nodes++
		switch s.Op {
		case "return":
			if a.f.Return == core.IntResult {
				if !a.constructorOK(s.Value) {
					return false
				}
				continue
			}
		case "let":
		case "assert":
			a.ids = append(a.ids, a.f.Obligation(s.ID))
		case "if":
			if !a.bodyOK(s.Then) || !a.bodyOK(s.Else) {
				return false
			}
		default:
			return false
		}
		if !a.exprOK(s.Value) {
			return false
		}
	}
	return true
}

func derive(p *core.Program, name string) (rec witness.Receipt, d *core.Diagnostic) {
	if f := p.ByName[name]; f != nil && f.Generic() {
		return deriveSelector(p, f)
	}
	return deriveTable(p, name, nil)
}
func deriveTable(p *core.Program, name string, output *policyTable) (rec witness.Receipt, d *core.Diagnostic) {
	f := p.ByName[name]
	if f == nil || f.Generic() || f.Task || f.Test || len(f.Ensures) == 0 || (f.Return != core.Int && f.Return != core.Bool && f.Return != core.IntResult) {
		return rec, invalid("ineligible function")
	}
	a := audit{output: output, f: f, nodes: 1, env: make(map[string]scalar)}
	size := big.NewInt(1)
	for _, b := range f.Params {
		if b.Type == core.Bool && b.Range == nil {
			size.Mul(size, big.NewInt(2))
		} else if b.Type == core.Int && b.Range != nil {
			width := new(big.Int).Sub(big.NewInt(b.Range.Hi), big.NewInt(b.Range.Lo))
			width.Add(width, big.NewInt(1))
			if width.Sign() <= 0 {
				return rec, invalid("empty interval")
			}
			size.Mul(size, width)
			a.ids = append(a.ids, f.Obligation("domain."+b.Name))
		} else {
			return rec, invalid("unsupported parameter")
		}
	}
	if !size.IsInt64() || size.Int64() > witness.MaxCases {
		return rec, invalid("domain limit reached")
	}
	for i, group := range [][]core.Clause{f.Requires, f.Ensures} {
		for _, c := range group {
			a.ids = append(a.ids, f.Obligation(c.ID))
			if i == 1 && f.Return == core.IntResult {
				if !a.outcomeOK(c.Value) {
					return rec, invalid("unsupported outcome contract")
				}
				continue
			}
			if !a.exprOK(c.Value) {
				return rec, invalid("unsupported contract")
			}
		}
	}
	n := len(f.Body)
	if f.Return != core.IntResult && (n == 1 || n == 2) && f.Body[n-1].Op == "return" && f.Body[n-1].Value.Op == "match" {
		if d := a.prepare(p, int(size.Int64())); d != nil {
			return rec, d
		}
	} else if !a.bodyOK(f.Body) || int64(a.nodes)*size.Int64() > witness.MaxWork {
		return rec, invalid("unsupported body or work limit")
	}
	rec = witness.Receipt{Schema: witness.Schema, Rule: witness.Rule, Edition: core.Edition, Source: core.Digest(p.Source), Function: f.Key(), Obligations: a.ids, Size: int(size.Int64())}
	if f.Return == core.IntResult {
		rec.Rule = witness.OutcomeRule
		if output != nil {
			output.nodes = a.nodes
		}
	} else if a.consumer != nil {
		rec.Rule = witness.ConsumerRule
		if n == 2 {
			rec.Rule = witness.GuardedRule
		}
		rec.Dependency = &a.consumer.edge
	}
	defer func() {
		if failure := recover(); failure != nil {
			if diag, ok := failure.(*core.Diagnostic); ok {
				rec = witness.Receipt{}
				d = diag
				return
			}
			panic(failure)
		}
	}()
	// Recursive enumeration is independent of the producer's mixed-radix walk.
	var enumerate func(int)
	enumerate = func(i int) {
		if i == len(f.Params) {
			row := a.row()
			if row != "-" {
				rec.Accepted++
			}
			rec.Rows = append(rec.Rows, row)
			return
		}
		b := f.Params[i]
		if b.Type == core.Bool {
			a.env[b.Name] = truth(false)
			enumerate(i + 1)
			a.env[b.Name] = truth(true)
			enumerate(i + 1)
		} else {
			for x := b.Range.Lo; ; x++ {
				a.env[b.Name] = number(x)
				enumerate(i + 1)
				if x == b.Range.Hi {
					break
				}
			}
		}
	}
	enumerate(0)
	if len(rec.Rows) != rec.Size || rec.Accepted == 0 {
		return witness.Receipt{}, invalid("vacuous or incomplete domain")
	}
	if f.Return == core.IntResult && !(a.sawOK && a.sawError) {
		return witness.Receipt{}, invalid("both admitted outcome variants are required")
	}
	if c := a.consumer; c != nil && (!c.ok || !c.err || (n == 2 && !c.bypass) || len(c.edge.Indices) != rec.Size) {
		return witness.Receipt{}, invalid("incomplete consumption")
	}
	return rec, nil
}

type scalar struct {
	n    *big.Int
	b    bool
	code string
}

func number(n int64) scalar { return scalar{n: big.NewInt(n)} }
func truth(b bool) scalar   { return scalar{b: b} }
func checked(n *big.Int, x *core.Expr) scalar {
	if !n.IsInt64() {
		panic(core.Error("E4101", "audit", x.Loc, "integer overflow during independent replay"))
	}
	return scalar{n: n}
}

func (a *audit) row() string {
	for _, c := range a.f.Requires {
		if !a.eval(c.Value).b {
			if a.output != nil {
				a.output.values = append(a.output.values, scalar{})
			}
			if a.consumer != nil {
				a.consumer.edge.Indices = append(a.consumer.edge.Indices, -1)
			}
			return "-"
		}
	}
	result, returned := a.block(a.f.Body)
	if !returned {
		panic(invalid("missing result"))
	}
	a.env["result"] = result
	for _, c := range a.f.Ensures {
		var holds bool
		if a.f.Return == core.IntResult {
			holds = a.checkOutcome(c.Value, result)
		} else {
			holds = a.eval(c.Value).b
		}
		if !holds {
			panic(core.Error("E4102", "audit", c.Loc, "false postcondition").For(a.f.Obligation(c.ID)))
		}
	}
	delete(a.env, "result")
	if a.f.Return == core.IntResult {
		if a.output != nil {
			a.output.values = append(a.output.values, result)
		}
		if result.n != nil {
			a.sawOK = true
			return "ok(" + result.n.String() + ")"
		}
		if result.code == "" {
			panic(invalid("missing outcome payload"))
		}
		a.sawError = true
		return "error(" + result.code + ")"
	}
	if result.n != nil {
		return result.n.String()
	}
	return strconv.FormatBool(result.b)
}

func (a *audit) block(body []*core.Stmt) (scalar, bool) {
	var names []string
	defer func() {
		for _, key := range names {
			delete(a.env, key)
		}
	}()
	for _, s := range body {
		if s.Op == "return" && a.f.Return == core.IntResult {
			x := s.Value
			if x.Value == "$errInt" {
				return scalar{code: x.Args[0].Value}, true
			}
			return a.eval(x.Args[0]), true
		}
		if a.consumer != nil && s.Op == "return" {
			if s.Value.Op == "match" {
				return a.consume(s.Value), true
			}
			a.consumer.bypass = true
			a.consumer.edge.Indices = append(a.consumer.edge.Indices, -2)
			return a.eval(s.Value), true
		}
		v := a.eval(s.Value)
		switch s.Op {
		case "let":
			a.env[s.Binding.Name] = v
			names = append(names, s.Binding.Name)
		case "assert":
			if !v.b {
				panic(core.Error("E4103", "audit", s.Loc, "false assertion").For(a.f.Obligation(s.ID)))
			}
		case "return":
			return v, true
		case "if":
			path := s.Else
			if v.b {
				path = s.Then
			}
			if out, ok := a.block(path); ok {
				return out, true
			}
		default:
			panic(invalid("unexpected statement"))
		}
	}
	return scalar{}, false
}

func (a *audit) eval(x *core.Expr) scalar {
	switch x.Op {
	case "name":
		v, ok := a.env[x.Value]
		if !ok {
			panic(invalid("undefined variable"))
		}
		return v
	case "text":
		return scalar{code: x.Value}
	case "bool":
		return truth(x.Value == "true")
	case "int":
		n, ok := new(big.Int).SetString(x.Value, 10)
		if !ok {
			panic(invalid("malformed integer"))
		}
		return checked(n, x)
	}
	l := a.eval(x.Args[0])
	switch x.Op {
	case "!":
		return truth(!l.b)
	case "neg":
		return checked(new(big.Int).Neg(l.n), x)
	case "&&":
		return truth(l.b && a.eval(x.Args[1]).b)
	case "||":
		return truth(l.b || a.eval(x.Args[1]).b)
	}
	r := a.eval(x.Args[1])
	n := new(big.Int)
	switch x.Op {
	case "+":
		return checked(n.Add(l.n, r.n), x)
	case "-":
		return checked(n.Sub(l.n, r.n), x)
	case "*":
		return checked(n.Mul(l.n, r.n), x)
	case "/", "%":
		if r.n.Sign() == 0 {
			panic(core.Error("E4104", "audit", x.Loc, "zero divisor during independent replay"))
		}
		if x.Op == "/" {
			return checked(n.Quo(l.n, r.n), x)
		}
		return checked(n.Rem(l.n, r.n), x)
	case "<":
		return truth(l.n.Cmp(r.n) < 0)
	case "<=":
		return truth(l.n.Cmp(r.n) <= 0)
	case ">":
		return truth(l.n.Cmp(r.n) > 0)
	case ">=":
		return truth(l.n.Cmp(r.n) >= 0)
	case "==", "!=":
		eq := l.b == r.b
		if x.Args[0].Type == core.Text {
			eq = l.code == r.code
		}
		if l.n != nil {
			eq = l.n.Cmp(r.n) == 0
		}
		if x.Op == "!=" {
			eq = !eq
		}
		return truth(eq)
	}
	panic(invalid("unexpected expression"))
}
