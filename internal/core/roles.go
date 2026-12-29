package core

import "strings"

// The only canonical name of a bare role is module.Type. Check the
// outer constructor before interpreting any qualifier inside a payload.
func (t Type) Role() bool {
	return !strings.ContainsAny(string(t), "<(") && strings.Contains(string(t), ".")
}

// Representation is for lowering and runtime argument checks. Keep qualified identity in signatures,
// references, compatibility checks and the finite source checker.
func (t Type) Representation() Type {
	if t.Payload().Role() {
		return IntResult
	}
	if t.Role() {
		return Int
	}
	return t
}

func (c *checker) checkRole(e *Expr) {
	t := Type(e.Value)
	owner, _, _ := strings.Cut(e.Value, ".")
	if !t.Role() {
		panic(Error("E1334", "type", e.NameLoc, "%s requires a distinct Int declaration, found %s", e.Op, t))
	}
	if owner != c.f.Module {
		panic(Error("E1334", "type", e.NameLoc, "only module %s may %s %s", owner, e.Op, t).Suggest("Use a function exported by the defining module."))
	}
	input, output := Int, t
	if e.Op == "unwrap" {
		input, output = t, Int
	}
	require(e.Args[0].Loc, e.Args[0].Type, input)
	e.Type = output
}
