package kernel

import (
	"github.com/Zeruik/eidra-lang/internal/core"
	"github.com/Zeruik/eidra-lang/internal/witness"
)

// Only the auditor populates these values. A zero scalar denotes an excluded row.
type policyTable struct {
	fn     *core.Func
	nodes  int
	values []scalar
}

type consumption struct {
	policy          policyTable
	edge            witness.Dependency
	ok, err, bypass bool
}

func (a *audit) prepare(p *core.Program, size int) *core.Diagnostic {
	body := a.f.Body
	if len(body) == 2 {
		g := body[0]
		if g.Op != "if" || len(g.Then) != 1 || g.Then[0].Op != "return" || len(g.Else) != 0 || !a.exprOK(g.Value) || !a.exprOK(g.Then[0].Value) {
			return invalid("invalid early exit")
		}
		a.nodes += 2
	}
	x := body[len(body)-1].Value
	if len(x.Args) != 3 || x.Args[0].Op != "call" || x.Args[0].Type != core.IntResult {
		return invalid("expected a policy call")
	}
	call := x.Args[0]
	leaf := p.ByName[call.Value]
	if leaf == nil || leaf.Return != core.IntResult || len(call.Args) != len(leaf.Params) {
		return invalid("invalid policy")
	}
	for _, arg := range call.Args {
		if arg.Op != "name" || arg.Value == "result" {
			return invalid("expected a forwarded parameter")
		}
	}
	a.nodes += 3 + len(call.Args)
	if !a.exprOK(x.Args[1]) {
		return invalid("unsupported consumer success arm")
	}
	a.reason = x.Match.Err.Name
	if !a.exprOK(x.Args[2]) {
		return invalid("unsupported consumer error arm")
	}
	a.reason = ""
	c := &consumption{policy: policyTable{fn: leaf}}
	rec, d := deriveTable(p, leaf.Key(), &c.policy)
	if d != nil {
		return d
	}
	if rec.Rule != witness.OutcomeRule || len(c.policy.values) != rec.Size {
		return invalid("incomplete policy")
	}
	work := int64(a.nodes)*int64(size) + int64(c.policy.nodes)*int64(size+rec.Size)
	if work > witness.MaxWork {
		return invalid("combined work limit")
	}
	c.edge.Function = rec.Function
	c.edge.ReceiptDigest = core.Digest(string(rec.Bytes()))
	a.consumer = c
	return nil
}

func (a *audit) consume(x *core.Expr) scalar {
	c := a.consumer
	args := x.Args[0].Args
	index, stride := 0, 1
	// Radices are small only after the kernel independently checks the policy.
	for j := len(args) - 1; j >= 0; j-- {
		v := a.eval(args[j])
		param := c.policy.fn.Params[j]
		if param.Type == core.Bool {
			if v.b {
				index += stride
			}
			stride *= 2
		} else {
			n := v.n.Int64()
			if n < param.Range.Lo || n > param.Range.Hi {
				panic(invalid("outside policy domain"))
			}
			index += int(n-param.Range.Lo) * stride
			stride *= int(param.Range.Hi - param.Range.Lo + 1)
		}
	}
	c.edge.Indices = append(c.edge.Indices, index)
	v := c.policy.values[index]
	var key string
	var arm *core.Expr
	switch {
	case v.n != nil:
		c.ok = true
		key, arm = x.Match.OK.Name, x.Args[1]
	case v.code != "":
		c.err = true
		key, arm = x.Match.Err.Name, x.Args[2]
	default:
		panic(invalid("caller reached excluded policy input"))
	}
	a.env[key] = v
	defer delete(a.env, key)
	return a.eval(arm)
}
