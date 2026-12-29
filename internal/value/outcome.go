package value

import "github.com/Zeruik/eidra-lang/internal/core"

// Payload is only called on the success edge of a checked result.
func (v Value) Payload() Value {
	if v.T == core.IntResult {
		return Int(v.I)
	}
	return v.L[0]
}

func (b *Budget) Outcome(loc core.Span, t core.Type, ok bool, x Value) Value {
	if !ok {
		v := b.Builtin(loc, "$errInt", []Value{x})
		v.T = t
		return v
	}
	if t == core.IntResult {
		return success(x.I)
	}
	b.Reserve(loc, 96)
	return Value{T: t, B: true, L: []Value{x}}
}
