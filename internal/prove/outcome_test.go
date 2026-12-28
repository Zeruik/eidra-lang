package prove_test

import (
	"os"
	"reflect"
	"strings"
	"testing"

	bc "github.com/Zeruik/eidra-lang/internal/bytecode"
	"github.com/Zeruik/eidra-lang/internal/core"
	"github.com/Zeruik/eidra-lang/internal/kernel"
	"github.com/Zeruik/eidra-lang/internal/prove"
	"github.com/Zeruik/eidra-lang/internal/ref"
	"github.com/Zeruik/eidra-lang/internal/value"
	"github.com/Zeruik/eidra-lang/internal/vm"
	"github.com/Zeruik/eidra-lang/internal/witness"
)

func TestOutcomeExecution(t *testing.T) {
	raw, err := os.ReadFile("../../examples/returns/deposit.eidra")
	if err != nil {
		t.Fatal(err)
	}
	src := string(raw)
	p, d := core.Analyze(src)
	if d != nil {
		t.Fatal(d)
	}
	name := "deposit.refund"
	r := prove.Verify(p, name)
	if r.Status != "proved-in-subset" || r.Rule != witness.OutcomeRule || r.Size != 1386 || r.Accepted != 1344 {
		t.Fatal(r.Diagnostic, r.Size, r.Accepted)
	}
	rec, d := kernel.Verify(src, name, r.Receipt)
	if d != nil {
		t.Fatal(d)
	}
	_, image, d := bc.Decode(bc.Encode(src, bc.Compile(p)))
	if d != nil {
		t.Fatal(d)
	}
	i := 0
	for day := -1; day <= 31; day++ {
		for n := 0; n <= 20; n++ {
			for _, bad := range []bool{false, true} {
				args := []value.Value{value.Int(int64(day)), value.Int(int64(n)), value.Bool(bad)}
				a, b := ref.Run(p, name, args, 1000), vm.Run(image, name, args, 1000)
				if !reflect.DeepEqual(a, b) {
					t.Fatal(i, a, b)
				}
				if day < 0 {
					if rec.Rows[i] != "-" || a.Err == nil || a.Err.Code != "E2101" {
						t.Fatal(i, a)
					}
				} else if a.Err != nil || rec.Rows[i] != a.Value.String() {
					t.Fatal(i, a, rec.Rows[i])
				}
				i++
			}
		}
	}
}

func TestOutcomeAdmission(t *testing.T) {
	const src = `edition 1;fn pay(x:Int in 0..1)->IntResult
 ensures check:match(result,.err(v)->"no_1"==v && x==0,.ok(v)->v==1/x);
 {if x==0{return errInt("no_1");} return okInt(1);}`
	good := proof(t, src)
	if good.Status != "proved-in-subset" {
		t.Fatal(good.Diagnostic)
	}
	for _, tc := range [][2]string{
		{"ensures", "requires only:x==0; ensures"},
		{"ensures", "requires only:x==1; ensures"},
		{"ensures", "requires only:false; ensures"},
		{"return okInt(1);", "if false{return readInt(\"1\");} return okInt(1);"},
		{"errInt(\"no_1\")", "errInt(\"no_\"+\"1\")"},
		{"\"no_1\"==v", "len(v)>0"},
		{"\"no_1\"==v", "v==v"},
		{"match(result", "match(okInt(1)"},
		{"1/x", "match(okInt(1),.ok(n)->n,.err(e)->0)"},
		{"0..1", "0..4096"},
		{"fn pay", "fn okInt(n:Int)->IntResult{return errInt(\"other\");} fn pay"},
		{"fn pay", "task pay"},
		{"\"no_1\"", "\"INVALID\""},
	} {
		s := strings.ReplaceAll(src, tc[0], tc[1])
		if r := proof(t, s); r.Status != "proof_unknown" || len(r.Receipt) != 0 {
			t.Errorf("%v: %s", tc, r.Status)
		}
		if _, d := kernel.Verify(s, "pay", good.Receipt); d == nil || d.Code != "E4100" {
			t.Errorf("%v: %v", tc, d)
		}
	}
}

func TestOutcomeLimitAndTrap(t *testing.T) {
	const src = `edition 1;fn f(x:Int in 0..4095)->IntResult
 ensures a:match(result,.ok(v)->v==x,.err(c)->c!="other");
 ensures b:match(result,.err(e)->x==0,.ok(n)->n>0);
 {if x==0{return errInt("zero");}return okInt(x);}`
	r := proof(t, src)
	if r.Status != "proved-in-subset" || r.Checked != 4096 {
		t.Fatal(r.Status, r.Diagnostic)
	}
	bad := strings.Replace(src, "okInt(x)", "okInt(1/(x-1))", 1)
	r = proof(t, bad)
	if r.Status != "counterexample" || r.Counterexample.Call != "f(1)" || r.Diagnostic.Code != "E2201" {
		t.Fatal(r)
	}
	if _, d := kernel.Verify(bad, "f", nil); d == nil || d.Code != "E4104" {
		t.Fatal(d)
	}
}
