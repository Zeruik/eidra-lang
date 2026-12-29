// Package vm executes validated EIB images. It never walks the source AST.
package vm

import (
	"strconv"

	"encoding/binary"

	bc "github.com/Zeruik/eidra-lang/internal/bytecode"
	"github.com/Zeruik/eidra-lang/internal/core"
	"github.com/Zeruik/eidra-lang/internal/value"
)

func Run(im *bc.Image, name string, args []value.Value, fuel int) value.Result {
	return value.Run(fuel, func(b *value.Budget) value.Value { return invoke(im, b, name, args) })
}

func invoke(im *bc.Image, b *value.Budget, name string, args []value.Value) value.Value {
	f := im.ByName[name]
	if f == nil || len(args) != len(f.Params) {
		panic(core.Error("E2203", "runtime", core.Span{}, "invalid entry or argument count"))
	}
	b.Enter(f.Loc, len(f.Slots))
	defer b.Leave()
	slots := make([]value.Value, len(f.Slots))
	for i, param := range f.Params {
		if args[i].T != f.Slots[i] {
			panic(core.Error("E2204", "runtime", param.Loc, "argument type mismatch"))
		}
		value.CheckRange(f.Name+"#domain."+param.Name, param.Range, args[i], param.Loc)
		slots[i] = args[i]
	}
	measures := make([]int64, f.Measures)
	var result value.Value
	stack := make([]value.Value, 0, 8)
	pop := func() value.Value {
		n := len(stack) - 1
		v := stack[n]
		stack[n] = value.Value{}
		stack = stack[:n]
		return v
	}
	for pc := 0; ; {
		at := pc * bc.Width
		op := f.Code[at]
		n := int(binary.LittleEndian.Uint32(f.Code[at+1:]))
		meta := &f.Table[pc]
		loc := meta.Loc
		pc++
		switch op {
		case bc.Tick:
			b.Tick(loc)
		case bc.Load:
			stack = append(stack, slots[n])
		case bc.Store:
			slots[n] = pop()
		case bc.Literal:
			stack = append(stack, meta.Literal)
		case bc.Unary:
			v := pop()
			stack = append(stack, value.Unary(loc, meta.Text, v))
		case bc.Binary:
			right := pop()
			left := pop()
			stack = append(stack, b.Binary(loc, meta.Text, left, right))
		case bc.Collect:
			input := pop()
			stack = append(stack, collect(im, b, meta, input))
		case bc.Fold:
			rows := pop()
			stack = append(stack, fold(im, b, meta, n, rows))
		case bc.Field:
			v := pop()
			stack = append(stack, v.L[n])
		case bc.Builtin, bc.Call, bc.Admit, bc.List, bc.Record:
			start := len(stack) - n
			operands := stack[start:]
			var v value.Value
			switch op {
			case bc.Builtin:
				if meta.Text == "$succeed" || meta.Text == "$fail" {
					v = b.Outcome(loc, meta.Type, meta.Text == "$succeed", operands[0])
				} else {
					v = b.Builtin(loc, meta.Text, operands)
				}
			case bc.Admit:
				target := im.ByName[meta.Text]
				rejected := 0
				for i, arg := range operands {
					b.Tick(loc)
					bounds := target.Params[i].Range
					if bounds != nil && (arg.I < bounds.Lo || arg.I > bounds.Hi) {
						rejected = i + 1
						break
					}
				}
				if rejected != 0 {
					v = b.Outcome(loc, meta.Type, false, value.Text("domain_"+strconv.Itoa(rejected)))
				} else {
					out := invoke(im, b, meta.Text, operands)
					v = b.Outcome(loc, meta.Type, true, out)
				}
			case bc.Call:
				v = invoke(im, b, meta.Text, operands)
			case bc.Record:
				v = b.Record(loc, meta.Type, meta.Text, operands)
			case bc.List:
				v = b.List(loc, meta.Type, operands)
			}
			clear(operands)
			stack = append(stack[:start], v)
		case bc.BranchErr:
			subject := pop()
			if subject.B {
				stack = append(stack, subject.Payload())
			} else {
				stack = append(stack, value.Text(subject.S))
				pc = n
			}
		case bc.BranchFalse:
			if !pop().B {
				pc = n
			}
		case bc.Jump:
			pc = n
		case bc.Short:
			cond := stack[len(stack)-1].B
			if cond == (meta.Text == "||") {
				pc = n
			} else {
				pop()
			}
		case bc.Requires, bc.Ensures, bc.Assert, bc.Invariant:
			value.Check(meta.Kind, meta.Text, pop(), loc)
		case bc.Reset:
			measures[n] = -1
		case bc.Decrease:
			value.Decrease(loc, meta.Text, &measures[n], pop().I)
		case bc.Save:
			result = pop()
		case bc.Result:
			stack = append(stack, result)
		case bc.Show:
			b.Show(loc, pop().S)
		case bc.Finish:
			if len(stack) != 0 {
				panic("unbalanced VM stack")
			}
			return result
		default:
			panic("unknown trusted instruction")
		}
	}
}
