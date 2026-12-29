package core

import "fmt"

// Arity has already been checked. Labels assert the correspondence between
// source and declaration positions. Never reorder the expressions.
func (c *checker) checkLabels(e *Expr, f *Func) {
	for i, label := range e.Labels {
		b := f.Params[i]
		if label.Name != b.Name {
			panic(Error("E1332", "type", label.Loc, "%s argument %d expects label %s, found %s", f.Key(), i+1, b.Name, label.Name).Suggest("Check the value and the parameter order before editing the label."))
		}
		detail := fmt.Sprintf("%s argument %d: %s: %s", f.Key(), i+1, b.Name, b.Type)
		if r := b.Range; r != nil {
			detail += fmt.Sprintf(" in %d..%d", r.Lo, r.Hi)
		}
		c.p.Refs = append(c.p.Refs, Reference{Use: label.Loc, Decl: b.Loc, Name: b.Name, Detail: detail, Scope: f.Key()})
	}
}
