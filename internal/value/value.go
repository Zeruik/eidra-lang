// Package value supplies concrete primitive operations and deterministic budgets.
// The reference evaluator and VM share these operations. The proof kernel does not.
package value

import (
	"math"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/Zeruik/eidra-lang/internal/core"
)

type Value struct {
	T core.Type
	I int64
	B bool
	S string
	L []Value
}

func Int(i int64) Value   { return Value{T: core.Int, I: i} }
func Bool(b bool) Value   { return Value{T: core.Bool, B: b} }
func Text(s string) Value { return Value{T: core.Text, S: s} }

func (v Value) Data() any {
	if v.T != core.IntResult && v.T.Payload() != "" {
		if v.B {
			return map[string]any{"ok": v.Payload().Data()}
		}
		return map[string]any{"error": v.S}
	}
	if v.T.Record() {
		obj := map[string]any{}
		for i, f := range v.T.Fields() {
			obj[f.Name] = v.L[i].Data()
		}
		return obj
	}
	switch v.T {
	case core.IntResult:
		if v.B {
			return map[string]any{"ok": v.I}
		}
		return map[string]any{"error": v.S}
	case core.Int:
		return v.I
	case core.Bool:
		return v.B
	case core.Text:
		return v.S
	case "":
		return nil
	}
	a := make([]any, len(v.L))
	for i, x := range v.L {
		a[i] = x.Data()
	}
	return a
}

func (v Value) String() string {
	if v.recordOutput() {
		return v.recordJSON()
	}
	switch v.T {
	case core.IntResult:
		if v.B {
			return "ok(" + strconv.FormatInt(v.I, 10) + ")"
		}
		return "error(" + v.S + ")"
	case core.Int:
		return strconv.FormatInt(v.I, 10)
	case core.Bool:
		return strconv.FormatBool(v.B)
	case core.Text:
		return v.S
	case "":
		return ""
	}
	var s strings.Builder
	s.WriteByte('[')
	for i, x := range v.L {
		if i != 0 {
			s.WriteString(", ")
		}
		if x.T == core.Text {
			s.WriteString(strconv.Quote(x.S))
		} else {
			s.WriteString(x.String())
		}
	}
	s.WriteByte(']')
	return s.String()
}

func Literal(t core.Type, s string) Value {
	switch t {
	case core.Int:
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			panic("invalid typed literal")
		}
		return Int(n)
	case core.Bool:
		return Bool(s == "true")
	case core.Text:
		return Text(s)
	}
	panic("unexpected literal type")
}

type Result struct {
	Value        Value
	Output       string
	Steps, Alloc int
	Err          *core.Diagnostic
}

type Budget struct {
	fuel, initial, alloc, depth int
	buf                         strings.Builder
}

func Run(fuel int, run func(*Budget) Value) (r Result) {
	if fuel < 1 || fuel > core.MaxSteps {
		r.Err = core.Error("E2000", "limit", core.Span{}, "fuel must be in 1..%d", core.MaxSteps)
		return
	}
	b := &Budget{fuel: fuel, initial: fuel}
	defer func() {
		r.Steps = b.initial - b.fuel
		r.Alloc = b.alloc
		if v := recover(); v != nil {
			if d, ok := v.(*core.Diagnostic); ok {
				r.Err = d
				return
			}
			panic(v)
		}
	}()
	r.Value = run(b)
	b.checkOutput(r.Value)
	r.Output = b.buf.String()
	return
}
func (b *Budget) Tick(loc core.Span) { b.charge(loc, 1) }
func (b *Budget) charge(loc core.Span, n int) {
	if n > b.fuel {
		b.fuel = 0
		panic(core.Error("E2001", "limit", loc, "execution fuel exhausted"))
	}
	b.fuel -= n
}
func (b *Budget) Reserve(loc core.Span, n int) {
	if n < 0 || n > core.MaxAlloc-b.alloc {
		panic(core.Error("E2002", "limit", loc, "allocation budget exhausted"))
	}
	b.alloc += n
}
func (b *Budget) Enter(loc core.Span, slots int) {
	b.Tick(loc)
	if b.depth >= core.MaxDepthCalls {
		panic(core.Error("E2003", "limit", loc, "call depth limit reached"))
	}
	b.depth++
	b.Reserve(loc, slots*96+64)
}
func (b *Budget) Leave() { b.depth-- }
func (b *Budget) Show(loc core.Span, s string) {
	if b.buf.Len()+len(s)+1 > core.MaxOutput {
		panic(core.Error("E2004", "limit", loc, "output limit reached"))
	}
	b.buf.WriteString(s)
	b.buf.WriteByte('\n')
}
func (b *Budget) checkOutput(v Value) {
	if v.recordOutput() {
		b.checkRecords(v)
		return
	}
	cost := b.buf.Len() + len(v.S)
	if v.T == core.IntResult {
		cost = b.buf.Len() + len(v.String())
	}
	for _, x := range v.L {
		cost += len(x.S) + 24
		if cost > core.MaxOutput {
			break
		}
	}
	if cost > core.MaxOutput {
		panic(core.Error("E2004", "limit", core.Span{}, "result exceeds output limit"))
	}
}
func CheckRange(name string, r *core.Domain, arg Value, loc core.Span) {
	if r != nil && (arg.I < r.Lo || arg.I > r.Hi) {
		panic(core.Error("E2100", "contract", loc, "argument outside %d..%d", r.Lo, r.Hi).For(name))
	}
}
func Check(kind, id string, v Value, loc core.Span) {
	if !v.B {
		panic(core.Error("E2101", "contract", loc, "%s failed", kind).For(id))
	}
}
func Decrease(loc core.Span, id string, previous *int64, next int64) {
	if next < 0 || (*previous >= 0 && next >= *previous) {
		panic(core.Error("E2102", "contract", loc, "decreases must be nonnegative and fall strictly").For(id))
	}
	*previous = next
}

func overflow(loc core.Span) {
	panic(core.Error("E2200", "runtime", loc, "Int overflow"))
}
func Unary(loc core.Span, op string, a Value) Value {
	switch op {
	case "!":
		return Bool(!a.B)
	case "neg":
		if a.I == math.MinInt64 {
			overflow(loc)
		}
		return Int(-a.I)
	}
	panic("bad unary")
}

func (b *Budget) Binary(loc core.Span, op string, a, c Value) Value {
	x, y := a.I, c.I
	switch op {
	case "+":
		if a.T == core.Text {
			if len(a.S)+len(c.S) > core.MaxText {
				panic(core.Error("E2005", "limit", loc, "text size limit reached"))
			}
			b.Reserve(loc, len(a.S)+len(c.S))
			return Text(a.S + c.S)
		}
		z := x + y
		if (x^z)&(y^z) < 0 {
			overflow(loc)
		}
		return Int(z)
	case "-":
		z := x - y
		if (x^y)&(x^z) < 0 {
			overflow(loc)
		}
		return Int(z)
	case "*":
		z := x * y
		if x != 0 && (x == -1 && y == math.MinInt64 || z/x != y) {
			overflow(loc)
		}
		return Int(z)
	case "/", "%":
		if y == 0 {
			panic(core.Error("E2201", "runtime", loc, "division by zero"))
		}
		if op == "%" {
			return Int(x % y)
		}
		if x == math.MinInt64 && y == -1 {
			overflow(loc)
		}
		return Int(x / y)
	case "==", "!=":
		same := b.equal(loc, a, c)
		return Bool(same == (op == "=="))
	case "<":
		return Bool(x < y)
	case "<=":
		return Bool(x <= y)
	case ">":
		return Bool(x > y)
	case ">=":
		return Bool(x >= y)
	case "&&":
		return Bool(a.B && c.B)
	case "||":
		return Bool(a.B || c.B)
	case "index":
		if a.T == core.Text {
			b.charge(loc, len(a.S)/32)
			if y >= 0 {
				for _, r := range a.S {
					if y == 0 {
						return Text(string(r))
					}
					y--
				}
			}
		} else if y >= 0 && y < int64(len(a.L)) {
			return a.L[y]
		}
		panic(core.Error("E2202", "runtime", loc, "index out of bounds"))
	}
	panic("bad binary")
}
func (b *Budget) List(loc core.Span, t core.Type, items []Value) Value {
	b.Reserve(loc, len(items)*96)
	return Value{T: t, L: append([]Value(nil), items...)}
}
func (b *Budget) Builtin(loc core.Span, name string, args []Value) Value {
	a := args[0]
	switch name {
	case "text":
		return Text(a.String())
	case "len":
		if a.T == core.Text {
			b.charge(loc, len(a.S)/32)
			return Int(int64(utf8.RuneCountInString(a.S)))
		}
		return Int(int64(len(a.L)))
	case "$readInt":
		b.charge(loc, len(a.S)/32)
		return readInt(a.S)
	case "$okInt":
		return success(a.I)
	case "$errInt":
		if !validCode(a.S) {
			panic(core.Error("E2211", "runtime", loc, "expected a lowercase error code matching [a-z][a-z0-9_]{0,31}"))
		}
		return failure(a.S)
	case "$isOk":
		return Bool(a.B)
	case "$errorCode":
		return Text(a.S)
	case "$valueOr":
		if a.B {
			return a.Payload()
		}
		return args[1]
	case "$parseInt":
		if len(a.S) <= 20 {
			if n, err := strconv.ParseInt(a.S, 10, 64); err == nil && strconv.FormatInt(n, 10) == a.S {
				return b.List(loc, core.List(core.Int), []Value{Int(n)})
			}
		}
		return Value{T: core.List(core.Int)}
	case "$csvTable":
		return b.csvTable(loc, a.S)
	case "$csvRows", "$csvFields", "$csvIssue":
		return b.csvRead(loc, name, a.S)
	case "$csvLine":
		return b.csvLine(loc, a.L)
	case "$split":
		sep := args[1].S
		if sep == "" {
			panic(core.Error("E2210", "runtime", loc, "split requires a nonempty separator"))
		}
		b.charge(loc, (len(a.S)+len(sep))/32)
		n := strings.Count(a.S, sep) + 1
		if n > core.MaxItems {
			panic(core.Error("E2006", "limit", loc, "list item limit reached"))
		}
		b.Reserve(loc, n*96)
		items := make([]Value, 0, n)
		for field := range strings.SplitSeq(a.S, sep) {
			items = append(items, Text(field))
		}
		return Value{T: core.List(core.Text), L: items}
	case "push":
		if len(a.L) >= core.MaxItems {
			panic(core.Error("E2006", "limit", loc, "list item limit reached"))
		}
		b.Reserve(loc, (len(a.L)+1)*96)
		items := make([]Value, len(a.L)+1)
		copy(items, a.L)
		items[len(a.L)] = args[1]
		return Value{T: a.T, L: items}
	}
	panic("bad builtin")
}

// Only the type checker can admit these erased non-scalar shapes, and
// only in a role postcondition. No user-defined equality or recursion.
func (b *Budget) equal(loc core.Span, a, c Value) bool {
	if a.T == core.IntResult || a.T == "Result<List<Int>>" {
		if a.B != c.B {
			return false
		}
		if !a.B {
			b.charge(loc, min(len(a.S), len(c.S))/32)
			return a.S == c.S
		}
		a, c = a.Payload(), c.Payload()
	}
	if a.T == "List<Int>" {
		if len(a.L) != len(c.L) {
			return false
		}
		b.charge(loc, len(a.L))
		for i, x := range a.L {
			if x.I != c.L[i].I {
				return false
			}
		}
		return true
	}
	if a.T == core.Text {
		b.charge(loc, min(len(a.S), len(c.S))/32)
	}
	return a.I == c.I && a.B == c.B && a.S == c.S
}
