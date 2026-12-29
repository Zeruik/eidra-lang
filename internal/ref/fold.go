package ref

import (
	"github.com/Zeruik/eidra-lang/internal/core"
	"github.com/Zeruik/eidra-lang/internal/value"
)

func (fr *frame) fold(e *core.Expr) value.Value {
	rows := fr.eval(e.Args[0])
	loc := e.NameLoc
	plan := e.Fold
	states := map[any]value.Value{}
	var order []any
	for _, row := range rows.L {
		k := row.L[e.Slot]
		id := fr.b.GroupKey(loc, k)
		state, exists := states[id]
		if !exists {
			fr.b.Reserve(loc, 192)
			state = call(fr.p, fr.b, plan.Init.Name, []value.Value{k}, false, nil)
			fr.b.KeepKey(loc, id, state, plan.StateSlot)
			order = append(order, id)
		}
		next := call(fr.p, fr.b, plan.Step.Name, []value.Value{state, row}, false, nil)
		fr.b.KeepKey(loc, id, next, plan.StateSlot)
		states[id] = next
	}
	out := value.Value{T: e.Type.Representation(), L: make([]value.Value, len(order))}
	for i, k := range order {
		out.L[i] = states[k]
	}
	return out
}
