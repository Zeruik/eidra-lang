package vm_test

import (
	"fmt"
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/Zeruik/eidra-lang/internal/core"
	"github.com/Zeruik/eidra-lang/internal/linker"
	"github.com/Zeruik/eidra-lang/internal/ref"
	"github.com/Zeruik/eidra-lang/internal/value"
	"github.com/Zeruik/eidra-lang/internal/vm"
)

func TestCollectInterruptions(t *testing.T) {
	for _, end := range []string{"true", "n != 2"} {
		p, im := program(t, `edition 1;
 task lines() -> List<Int> {show "once"; return [4,7,9];}
 fn shift(n:Int,x:Int)->Int {return n+x;}
 fn keep(n:Int,x:Int)->Bool requires valid: `+end+`; {return x!=9;}
 task main()->List<Int> {return collect(->shift,lines(),->keep);}`)
		r := compare(t, p, im, 1000)
		if end == "true" {
			if r.Err != nil || r.Output != "once\n" || r.Value.String() != "[5, 12]" {
				t.Fatal(r)
			}
		} else if r.Err == nil || r.Err.Code != "E2101" || r.Output != "" {
			t.Fatal(r)
		}
		for i := 1; i <= r.Steps; i++ {
			compare(t, p, im, i)
		}
	}
}

type execution func() value.Result

func stockProgram(t *testing.T, n int, batch bool) ([2]execution, value.Result) {
	t.Helper()
	texts := map[string]string{}
	for _, name := range []string{"stock", "entry", "totals", "limits"} {
		data, err := os.ReadFile("../../examples/stocktake/" + name + ".eidra")
		if err != nil {
			t.Fatal(err)
		}
		texts[name] = string(data)
	}
	s := texts["stock"]
	rows := strings.TrimSuffix(strings.Repeat(`"A|1", "B|-2", "A|bad", "C|51", `, n/4), ", ")
	s = s[:strings.Index(s, "let lines")] + "let lines = [" + rows + "];\n    " + s[strings.Index(s, "var rows"):]
	if batch {
		s = s[:strings.Index(s, "var rows")] + "let rows = collect(-> entry.decode, lines);\n    " + s[strings.Index(s, "let groups"):]
	}
	texts["stock"] = s
	linked, issue := linker.Link("stock", texts)
	if issue != nil {
		t.Fatal(issue.Unit, issue.D)
	}
	p, im := program(t, linked.Source)
	r := compare(t, p, im, core.MaxSteps)
	if !batch && n >= 512 {
		if r.Err == nil || r.Err.Code != "E2002" {
			t.Fatal(n, r)
		}
	} else {
		if r.Err != nil || r.Output != "" {
			t.Fatal(n, r)
		}
		group := func(k string, ok, bad, net, last int) any {
			return map[string]any{"sku": k, "accepted": int64(ok), "rejected": int64(bad), "net": int64(net), "lastLine": int64(last)}
		}
		q := n / 4
		want := []any{group("A", q, q, q, n-1), group("B", q, 0, -2*q, n-2), group("C", 0, q, 0, n)}
		if !reflect.DeepEqual(r.Value.Data(), want) {
			t.Fatal(n, r.Value.Data())
		}
	}
	return [2]execution{func() value.Result { return ref.Run(p, "main", nil, core.MaxSteps) }, func() value.Result { return vm.Run(im, "main", nil, core.MaxSteps) }}, r
}

func TestCollectionBenchmark(t *testing.T) {
	for _, n := range []int{64, 256, 360, 512, 1024} {
		old, a := stockProgram(t, n, false)
		batch, b := stockProgram(t, n, true)
		if a.Err != nil {
			t.Logf("n=%d push=%s collect=%d", n, a.Err.Code, b.Alloc)
			continue
		}
		if !reflect.DeepEqual(a.Value, b.Value) || b.Alloc >= a.Alloc {
			t.Fatal(n, a, b)
		}
		t.Logf("n=%d logical push=%d collect=%d", n, a.Alloc, b.Alloc)
		if os.Getenv("EIDRA_BENCH") != "1" {
			continue
		}
		for engine, name := range []string{"ref", "vm"} {
			runs := [2]execution{old[engine], batch[engine]}
			expected := [2]value.Result{a, b}
			var samples [2][]int64
			for pair := -2; pair < 32; pair++ {
				for j := 0; j < 2; j++ {
					which := (pair + j) & 1
					start := time.Now()
					got := runs[which]()
					elapsed := time.Since(start).Nanoseconds()
					if !reflect.DeepEqual(got, expected[which]) {
						t.Fatal(n, name, pair)
					}
					if pair >= 0 {
						samples[which] = append(samples[which], elapsed)
					}
				}
			}
			for k, mode := range []string{"push", "collect"} {
				values := samples[k]
				raw := fmt.Sprint(values)
				sort.Slice(values, func(i, j int) bool { return values[i] < values[j] })
				t.Logf("n=%d %s %s p50=%dns p95=%dns raw=%s", n, name, mode, values[15], values[30], raw)
			}
		}
	}
}
