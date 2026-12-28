package prove_test

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/Zeruik/eidra-lang/internal/core"
	"github.com/Zeruik/eidra-lang/internal/kernel"
	"github.com/Zeruik/eidra-lang/internal/prove"
	"github.com/Zeruik/eidra-lang/internal/witness"
)

func proof(t *testing.T, src string) prove.Report {
	t.Helper()
	p, d := core.Analyze(src)
	if d != nil {
		t.Fatal(d, src)
	}
	return prove.Verify(p, "")
}
func TestFinite(t *testing.T) {
	src := `edition 1;
    fn f(x: Int in -5..5, b: Bool) -> Int
    requires allowed: x != 0;
    ensures correct: !b || result == -x;
    ensures signs: b || result == x;
    {
        let d = 7 / x;
        assert trunc: d * x + 7 % x == 7;
        if b {return -x;}
        return x;
    }`
	r := proof(t, src)
	if r.Status != "proved-in-subset" || r.Accepted != 20 || r.Size != 22 {
		t.Fatal(r, r.Diagnostic)
	}
	rec, d := kernel.Verify(src, "f", r.Receipt)
	if d != nil || len(rec.Rows) != 22 || rec.Rows[0] != "-5" || rec.Rows[1] != "5" || rec.Rows[10] != "-" || rec.Rows[11] != "-" {
		t.Fatal(rec, d)
	}
}
func TestBoundaryProofs(t *testing.T) {
	for _, fn := range []string{
		"fn f() -> Bool ensures fact: result; {return true || 5/0>0;}",
		"fn f(x:Int in 9223372036854775806..9223372036854775807)->Int ensures fact: result > 0; {return x;}",
		"fn f(x:Int in -9223372036854775808..-9223372036854775807)->Bool ensures fact: result; {return x % -1 == 0;}",
		"fn f(x:Int in 0..4095)->Int ensures fact: result < 4096; {return x;}",
		"fn f(b:Bool)->Bool ensures fact: result==b; {if b {let t=true; return t;} else {let t=false;return t;}}",
	} {
		r := proof(t, "edition 1;"+fn)
		if r.Status != "proved-in-subset" {
			t.Error(fn, r.Diagnostic)
		}
	}
}
func TestUnknown(t *testing.T) {
	for _, fn := range []string{
		"fn f(x:Int)->Int ensures pass: true; {return x;}",
		"fn f(x:Int in -9223372036854775808..9223372036854775807)->Int ensures pass: true; {return x;}",
		"fn f(x:Int in 0..4096)->Int ensures pass: true; {return x;}",
		"fn f(x:Int in 0..64,y:Int in 0..64)->Int ensures pass: true; {return x;}",
		"fn f(b:Bool)->Int requires vacuous: b && !b; ensures pass: true; {return 0;}",
		"fn f()->Int ensures pass: true; {if false {while true {}} return 0;}",
		"fn f()->Int ensures pass: true; {var n=0;return n;}",
		"fn f()->Int ensures pass: true; {return len([1]);}",
		"fn f()->Int {return 1;}",
		"task f()->Int ensures pass: true; {return 1;}",
		"fn f()->Int ensures pass: true; {return g();} fn g()->Int {return 1;}",
		"fn f()->Int ensures pass: true; {return 1;} fn g()->Int ensures pass: true; {return 1;}",
	} {
		src := "edition 1;" + fn
		r := proof(t, src)
		if r.Status != "proof_unknown" || r.Receipt != nil {
			t.Fatal(fn, r)
		}
		if _, d := kernel.Verify(src, "f", []byte("{}")); d == nil {
			t.Fatal("unsound empty receipt")
		}
	}
}
func TestCounterexamples(t *testing.T) {
	for _, fn := range []string{
		"fn f(x:Int in 0..2)->Int ensures bad: result < 2; {return x;}",
		"fn f(x:Int in 0..2)->Int requires bad: 1/x>0; ensures pass: true; {return x;}",
		"fn f(x:Int in 0..2)->Int ensures bad: result/x >= 1; {return x;}",
		"fn f(x:Bool)->Int ensures pass: true; {assert first: x; return 0;}",
		"fn f()->Int ensures pass: true; {return 9223372036854775807+1;}",
		"fn f()->Int ensures pass: true; {return -9223372036854775808 / -1;}",
	} {
		src := "edition 1;" + fn
		r := proof(t, src)
		if r.Status != "counterexample" || r.Counterexample == nil || r.Receipt != nil {
			t.Fatal(fn, r)
		}
		if _, d := kernel.Verify(src, "f", nil); d == nil || d.Code == "E4100" {
			t.Fatal("expected independent failure", fn, d)
		}
	}
}
func TestReceiptMutations(t *testing.T) {
	data, err := os.ReadFile("../../examples/signal.eidra")
	if err != nil {
		t.Fatal(err)
	}
	src := string(data)
	r := proof(t, src)
	if r.Status != "proved-in-subset" {
		t.Fatal(r)
	}
	reject := func(s, name string, raw []byte) {
		t.Helper()
		if _, d := kernel.Verify(s, name, raw); d == nil {
			t.Fatal("accepted altered receipt", string(raw))
		}
	}
	reject(src+" ", "normalize", r.Receipt)
	reject(src, "main", r.Receipt)
	reject(strings.Replace(src, "result <= 8", "true", 1), "normalize", r.Receipt)
	reject(src, "normalize", append(bytes.Clone(r.Receipt), ' '))
	reject(src, "normalize", bytes.Replace(r.Receipt, []byte("{"), []byte(`{"schema":"eidra.receipt/1",`), 1))
	for _, modify := range []func(*witness.Receipt){
		func(r *witness.Receipt) { r.Rows[0] = "-" },
		func(r *witness.Receipt) { r.Rows[2] = "123" },
		func(r *witness.Receipt) { r.Rows = r.Rows[1:] },
		func(r *witness.Receipt) { r.Rule = "untrusted" },
		func(r *witness.Receipt) { r.Accepted-- },
		func(r *witness.Receipt) { r.Size++ },
		func(r *witness.Receipt) { r.Obligations = nil },
		func(r *witness.Receipt) { r.Source = "" },
	} {
		var rec witness.Receipt
		if err := json.Unmarshal(r.Receipt, &rec); err != nil {
			t.Fatal(err)
		}
		modify(&rec)
		reject(src, r.Function, rec.Bytes())
	}
}
