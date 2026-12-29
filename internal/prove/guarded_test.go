package prove_test

import (
	bc "github.com/Zeruik/eidra-lang/internal/bytecode"
	"github.com/Zeruik/eidra-lang/internal/core"
	"github.com/Zeruik/eidra-lang/internal/kernel"
	"github.com/Zeruik/eidra-lang/internal/linker"
	"github.com/Zeruik/eidra-lang/internal/prove"
	"github.com/Zeruik/eidra-lang/internal/ref"
	"github.com/Zeruik/eidra-lang/internal/value"
	"github.com/Zeruik/eidra-lang/internal/vm"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestPrintShop(t *testing.T) {
	files := map[string]string{}
	for _, unit := range []string{"batch", "dispatch", "invoice", "tariff"} {
		raw, err := os.ReadFile("../../examples/printshop/" + unit + ".eidra")
		if err != nil {
			t.Fatal(err)
		}
		files[unit] = string(raw)
	}
	g, issue := linker.Link("batch", files)
	if issue != nil {
		t.Fatal(issue)
	}
	_, image, d := bc.Decode(bc.Encode(g.Source, bc.Compile(g.AST)))
	if d != nil {
		t.Fatal(d)
	}
	for _, target := range []string{"invoice.charge", "dispatch.split"} {
		r := prove.Verify(g.AST, target)
		if r.Rule != "finite-guarded/1" || r.Status != "proved-in-subset" {
			t.Fatal(r.Diagnostic)
		}
		rec, d := kernel.Verify(g.Source, target, r.Receipt)
		if d != nil {
			t.Fatal(d)
		}
		bill := target == "invoice.charge"
		count := 26
		if bill {
			count = 56
		}
		if len(rec.Rows) != count {
			t.Fatal(count)
		}
		for i, row := range rec.Rows {
			n, color, free := i/2, i%2, false
			if bill {
				n, color, free = i/4-1, i/2%2, i%2 == 1
			}
			args := []value.Value{value.Int(int64(n)), value.Bool(color == 1)}
			if bill {
				args = append(args, value.Bool(free))
			}
			a, b := ref.Run(g.AST, target, args, 1000), vm.Run(image, target, args, 1000)
			if !reflect.DeepEqual(a, b) {
				t.Fatal(i, a, b)
			}
			index := 2*n + color
			want := strconv.FormatBool(n > 10)
			if n == 0 || free {
				index = -2
			}
			if bill {
				cents := n*[]int{3, 8}[color] + 5
				if n > 10 {
					cents = -1
				}
				if free || n == 0 {
					cents = 0
				}
				want = strconv.Itoa(cents)
			}
			if n < 0 {
				index = -1
				want = "-"
				if a.Err == nil || a.Err.Code != "E2101" {
					t.Fatal(i)
				}
			} else if a.Err != nil || a.Value.String() != want {
				t.Fatal(i, a)
			}
			if want != row || index != rec.Dependency.Indices[i] {
				t.Fatal(i, row, index)
			}
		}
		for _, idx := range []int{-1, 0, 2} {
			rec.Dependency.Indices[0] = idx
			if bill && idx == -1 {
				continue
			}
			if _, d := kernel.Verify(g.Source, target, rec.Bytes()); d == nil {
				t.Fatal("tampered edge")
			}
		}
	}
	for _, tc := range [][3]string{
		{"if proof || pages == 0", "if proof", "invoice.charge(0, false, false)"},
		{"return 0;", "return 1;", "invoice.charge(0, false, false)"},
		{"if proof || pages == 0", "if true", "invoice.charge(1, false, false)"},
		{"valid: pages >= 0", "valid: pages == 0", ""},
		{"valid: pages >= 0", "valid: pages > 0 && !proof", ""},
		{"valid: pages >= 0", "valid: pages >= 0 && pages <= 10", ""},
		{"return 0;", "return len(\"\");", ""},
		{"return okInt(pages * 8)", "return okInt(pages * 7)", ""},
	} {
		src := strings.Replace(g.Source, tc[0], tc[1], 1)
		p, d := core.Analyze(src)
		if d != nil {
			t.Fatal(tc, d)
		}
		r := prove.Verify(p, "invoice.charge")
		if len(r.Receipt) > 0 {
			t.Fatal(tc)
		}
		if tc[2] == "" {
			if r.Status != "proof_unknown" {
				t.Fatal(tc, r.Status)
			}
		} else if r.Counterexample == nil || r.Counterexample.Call != tc[2] {
			t.Fatal(tc, r.Diagnostic)
		}
		if _, d := kernel.Verify(src, "invoice.charge", nil); d == nil || strings.Contains(d.Message, "canonical rows") {
			t.Fatal(tc, d)
		}
	}
}
func TestGuardWork(t *testing.T) {
	const program = `edition 1;
 module paper {
 fn cost(colour:Bool)->IntResult
 ensures valid:match(result,.ok(n)->n==8,.err(c)->c=="mono");
 {if colour{return okInt(8);}return errInt("mono");}
 }
 fn charge(colour:Bool,copies:Int in 0..2047)->Int
 ensures total:result>=0;
 {if copies==0{return 0;} return match(paper.cost(colour),.ok(n)->n*copies,.err(c)->3*copies);}`
	var extra strings.Builder
	for i := 0; i < 80; i++ {
		extra.WriteString("assert ok" + strconv.Itoa(i) + ":colour==colour;")
	}
	for _, tc := range []struct{ src, reason string }{
		{program, ""},
		{strings.Replace(program, "2047", "2048", 1), "domain"},
		{strings.Replace(program, "if colour", extra.String()+"if colour", 1), "combined"},
	} {
		p, d := core.Analyze(tc.src)
		if d != nil {
			t.Fatal(d)
		}
		r := prove.Verify(p, "charge")
		if tc.reason == "" {
			if r.Status != "proved-in-subset" || r.Size != 4096 || r.Coverage == nil || r.Coverage.Bypassed != 2 || r.Coverage.Called != 4094 {
				t.Fatal(r.Status, r.Diagnostic)
			}
		} else {
			if r.Status != "proof_unknown" || r.Checked != 0 || r.Receipt != nil || r.Coverage != nil || !strings.Contains(r.Diagnostic.Message, tc.reason) {
				t.Fatal(r.Status, r.Diagnostic)
			}
			if _, d := kernel.Verify(tc.src, "charge", nil); d == nil || !strings.Contains(d.Message, tc.reason) {
				t.Fatal(d)
			}
		}
	}
}
