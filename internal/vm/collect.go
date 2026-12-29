package vm

import (
	bc "github.com/Zeruik/eidra-lang/internal/bytecode"
	"github.com/Zeruik/eidra-lang/internal/value"
)

func collect(im *bc.Image, b *value.Budget, meta *bc.Meta, input value.Value) value.Value {
	plan := meta.Collect
	b.Reserve(meta.Loc, len(input.L)*96)
	items := make([]value.Value, len(input.L))
	count := 0
	for i, v := range input.L {
		b.Tick(meta.Loc)
		args := []value.Value{value.Int(int64(i) + 1), v}
		mapped := invoke(im, b, plan.Mapper, args)
		if plan.Gather {
			if !mapped.B {
				return b.Outcome(meta.Loc, meta.Type, false, value.Text(mapped.S))
			}
			items[i] = mapped.Payload()
			continue
		}
		if plan.Keep != "" {
			args[1] = mapped
			if !invoke(im, b, plan.Keep, args).B {
				continue
			}
		}
		items[count] = mapped
		count++
	}
	if plan.Gather {
		return b.Outcome(meta.Loc, meta.Type, true, value.Value{T: meta.Type.Payload(), L: items})
	}
	return value.Value{T: meta.Type, L: items[:count]}
}
