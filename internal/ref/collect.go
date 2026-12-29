package ref

import (
	"github.com/Zeruik/eidra-lang/internal/core"
	"github.com/Zeruik/eidra-lang/internal/value"
)

func (fr *frame) collect(e *core.Expr) value.Value {
	rows := fr.eval(e.Args[0])
	fr.b.Reserve(e.Loc, 96*len(rows.L))
	t := e.Type.Representation()
	if e.Op == "gather" {
		t = t.Payload()
	}
	out := value.Value{T: t, L: make([]value.Value, 0, len(rows.L))}
	for i, row := range rows.L {
		fr.b.Tick(e.Loc)
		line := value.Int(int64(i + 1))
		item := call(fr.p, fr.b, e.Collect.Mapper.Name, []value.Value{line, row}, false, nil)
		if e.Op == "gather" {
			if !item.B {
				return fr.b.Outcome(e.Loc, e.Type.Representation(), false, value.Text(item.S))
			}
			item = item.Payload()
		}
		if keep := e.Collect.Keep.Name; keep != "" && !call(fr.p, fr.b, keep, []value.Value{line, item}, false, nil).B {
			continue
		}
		out.L = append(out.L, item)
	}
	if e.Op == "gather" {
		return fr.b.Outcome(e.Loc, e.Type.Representation(), true, out)
	}
	return out
}
