package vm

import (
	bc "github.com/Zeruik/eidra-lang/internal/bytecode"
	"github.com/Zeruik/eidra-lang/internal/value"
)

func fold(im *bc.Image, b *value.Budget, meta *bc.Meta, slot int, rows value.Value) value.Value {
	plan, loc := meta.Fold, meta.Loc
	positions := map[any]int{}
	result := value.Value{T: meta.Type}
	for _, item := range rows.L {
		key := item.L[slot]
		id := b.GroupKey(loc, key)
		index, found := positions[id]
		if !found {
			b.Reserve(loc, 192)
			initial := invoke(im, b, plan.Init, []value.Value{key})
			b.KeepKey(loc, id, initial, plan.StateSlot)
			index = len(result.L)
			positions[id] = index
			result.L = append(result.L, initial)
		}
		updated := invoke(im, b, plan.Step, []value.Value{result.L[index], item})
		b.KeepKey(loc, id, updated, plan.StateSlot)
		result.L[index] = updated
	}
	return result
}
