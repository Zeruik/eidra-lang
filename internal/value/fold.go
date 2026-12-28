package value

import "github.com/Zeruik/eidra-lang/internal/core"

// Only scalar keys reach here. The table is a lookup index, never an ordering.
func (b *Budget) GroupKey(loc core.Span, key Value) any {
	b.Tick(loc)
	b.charge(loc, len(key.S)/32)
	return key.Data()
}
func (b *Budget) KeepKey(loc core.Span, expected any, state Value, slot int) {
	got := state.L[slot]
	if text, ok := expected.(string); ok {
		b.charge(loc, len(text)/32)
	}
	if got.Data() != expected {
		panic(core.Error("E2212", "contract", loc, "foldBy reducer changed the group key"))
	}
}
