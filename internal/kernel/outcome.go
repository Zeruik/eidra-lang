package kernel

import (
	"strings"

	"github.com/Zeruik/eidra-lang/internal/core"
)

// The audit rule operates on resolved symbols, never the source spelling of
// shadowable constructors. Both arms are inspected before any row is replayed.
func codeLiteral(x *core.Expr) bool {
	const letters = "abcdefghijklmnopqrstuvwxyz"
	if x.Op != "text" || len(x.Value) == 0 || len(x.Value) > 32 || strings.IndexByte(letters, x.Value[0]) < 0 {
		return false
	}
	for _, c := range x.Value[1:] {
		if !strings.ContainsRune(letters+"0123456789_", c) {
			return false
		}
	}
	return true
}

func (a *audit) constructorOK(x *core.Expr) bool {
	if x.Op != "call" || x.Type != core.IntResult || len(x.Args) != 1 {
		return false
	}
	a.nodes++
	child := x.Args[0]
	if x.Value == "$okInt" {
		return child.Type == core.Int && a.exprOK(child)
	}
	a.nodes++
	return x.Value == "$errInt" && codeLiteral(child)
}

func (a *audit) outcomeOK(x *core.Expr) bool {
	if x.Op != "match" || x.Type != core.Bool || len(x.Args) != 3 {
		return false
	}
	subj := x.Args[0]
	if subj.Op != "name" || subj.Type != core.IntResult || subj.Slot != -1 || subj.Value != "result" {
		return false
	}
	a.nodes += 2
	if !a.exprOK(x.Args[1]) {
		return false
	}
	a.reason = x.Match.Err.Name
	valid := a.exprOK(x.Args[2])
	a.reason = ""
	return valid
}

func (a *audit) checkOutcome(x *core.Expr, v scalar) bool {
	arm, binder := x.Args[1], x.Match.OK.Name
	if v.code != "" {
		arm, binder = x.Args[2], x.Match.Err.Name
	}
	a.env[binder] = v
	defer delete(a.env, binder)
	return a.eval(arm).b
}
