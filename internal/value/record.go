package value

import (
	"encoding/json"
	"github.com/Zeruik/eidra-lang/internal/core"
	"strings"
)

// Store slots in canonical order after the caller has evaluated every operand.
func (b *Budget) Record(loc core.Span, t core.Type, labels string, args []Value) Value {
	b.Reserve(loc, 96*len(args))
	v := Value{T: t, L: make([]Value, len(args))}
	names := strings.Split(labels, ",")
	for i, f := range t.Fields() {
		for j, label := range names {
			if f.Name == label {
				v.L[i] = args[j]
				break
			}
		}
	}
	return v
}
func (v Value) recordOutput() bool {
	return v.T.Record() || v.T.Item().Record() || (v.T != core.IntResult && v.T.Payload() != "")
}
func (v Value) recordJSON() string {
	raw, err := json.Marshal(v.Data())
	if err != nil {
		panic(err)
	}
	return string(raw)
}

// Stop before expanding a batch of repeated references into a large JSON tree.
func (b *Budget) checkRecords(v Value) {
	left := core.MaxOutput - b.buf.Len()
	if v.B && strings.HasPrefix(string(v.T.Payload()), "List<") {
		left -= len(`{"ok":}`)
		v = v.Payload()
	}
	if v.T.Record() || v.T.Payload() != "" {
		left -= len(v.recordJSON())
	} else {
		left -= 2
		for i, row := range v.L {
			if i > 0 {
				left--
			}
			left -= len(row.recordJSON())
			if left < 0 {
				break
			}
		}
	}
	if left < 0 {
		panic(core.Error("E2004", "limit", core.Span{}, "result exceeds output limit"))
	}
}
