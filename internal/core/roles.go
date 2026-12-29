package core

import "strings"

// The only canonical name of a bare role is module.Type. Check the
// outer constructor before interpreting any qualifier inside a payload.
func (t Type) Role() bool {
	return t == roleVar || !strings.ContainsAny(string(t), "<(") && strings.Contains(string(t), ".")
}

// Only nominal leaves retain a qualifier after alias expansion.
func (t Type) ContainsRole() bool { return t.openRole() || strings.Contains(string(t), ".") }

// Representation is used only after source checking. Never compare erased APIs.
func (t Type) Representation() Type {
	if !t.ContainsRole() {
		return t
	}
	if t.Role() {
		return Int
	}
	if p := t.Payload(); p != "" {
		if p.Role() {
			return IntResult
		}
		return "Result<" + p.Representation() + ">"
	}
	if i := t.Item(); i != "" {
		return List(i.Representation())
	}
	fields := t.Fields()
	for i := range fields {
		fields[i].Type = fields[i].Type.Representation()
	}
	return shape(fields)
}

// Walk matching constructors only. Fields are already in canonical order.
func roleMismatch(got, want Type, path string) string {
	if got == want || (!got.ContainsRole() && !want.ContainsRole()) {
		return ""
	}
	if got.Role() || want.Role() {
		return path
	}
	if a, b := got.Payload(), want.Payload(); a != "" && b != "" {
		return roleMismatch(a, b, path+".ok")
	}
	if a, b := got.Item(), want.Item(); a != "" && b != "" && got != Text && want != Text {
		return roleMismatch(a, b, path+"[]")
	}
	a, b := got.Fields(), want.Fields()
	if len(a) != len(b) {
		return ""
	}
	for i, f := range a {
		if f.Name != b[i].Name {
			return ""
		}
	}
	for i, f := range a {
		if hit := roleMismatch(f.Type, b[i].Type, path+"."+f.Name); hit != "" {
			return hit
		}
	}
	return ""
}

func (c *checker) checkRole(e *Expr) {
	t := Type(e.Value)
	owner, _, _ := strings.Cut(e.Value, ".")
	if t == roleVar {
		panic(Error("E1338", "type", e.NameLoc, "T is opaque: %s requires a concrete role in its defining module", e.Op))
	}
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
