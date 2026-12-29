package vm_test

import (
	"testing"

	"github.com/Zeruik/eidra-lang/internal/core"
	"github.com/Zeruik/eidra-lang/internal/prove"
)

func TestAdmission(t *testing.T) {
	const guard = `fn f(x:Int in 1..2,y:Int in 0..1)->Int requires pos:y>0;{return x/y;}`
	const ordered = `task arg(x:Int)->Int{show text(x);return x;}`
	for _, c := range []struct{ src, want, out, code string }{
		{guard + ordered + `task main()->IntResult{return admit(-> f,arg(4),arg(0));}`, "error(domain_1)", "4\n0\n", ""},
		{guard + ordered + `task main()->IntResult{return admit(-> f,arg(1),arg(1));}`, "ok(1)", "1\n1\n", ""},
		{guard + `fn main()->IntResult{return admit(-> f,1,0);}`, "", "", "E2101"},
		{guard + `fn main()->IntResult{return admit(-> f,3,1/0);}`, "", "", "E2201"},
		{guard + `fn main()->Int{return f(3,1);}`, "", "", "E2100"},
		{guard + `fn inner(x:Int in 1..4)->Int{return f(x,1);}fn main()->IntResult{return admit(->inner,3);}`, "", "", "E2100"},
		{guard + `fn main()->Result<Text> ensures must:isOk(result);{try n=admit(->f,1,2);succeed text(n);}`, "", "", "E2101"},
		{`fn f(x:Int in 1..1)->Int ensures bad:result>1;{return x;}fn main()->IntResult{return admit(->f,1);}`, "", "", "E2101"},
		{`fn f(t:Text,n:Int in -1..0)->List<Text>{return [t];}fn main()->Result<List<Text>>{return admit(->f,"x",-1);}`, `{"ok":["x"]}`, "", ""},
		{`fn f(t:Text,n:Int in -1..0)->Bool{return true;}fn main()->Result<Bool>{return admit(->f,"x",-2);}`, `{"error":"domain_2"}`, "", ""},
		{`fn f(n:Int in 2..2)->Record(x:Int){return record(x:n);}fn main()->Result<Record(x:Int)>{return admit(->f,2);}`, `{"ok":{"x":2}}`, "", ""},
		{`fn admit(a:Int)->Int{return a;}fn main()->Int{return admit(4);}`, "4", "", ""},
	} {
		src := "edition 1;" + c.src
		formatted, d := core.Format(src)
		if d != nil {
			t.Fatal(d)
		}
		for _, s := range []string{src, formatted} {
			p, im := program(t, s)
			r := compare(t, p, im, core.MaxSteps)
			if c.code != "" {
				if r.Err == nil || r.Err.Code != c.code {
					t.Fatal(s, r)
				}
				continue
			}
			if r.Err != nil || r.Output != c.out || r.Value.String() != c.want {
				t.Fatal(s, r.Err, r.Output, r.Value.String())
			}
			for i := 1; i < r.Steps; i++ {
				cut := compare(t, p, im, i)
				if cut.Err == nil || cut.Err.Code != "E2001" || cut.Output != "" {
					t.Fatal(i, cut)
				}
			}
		}
	}
}
func TestAdmissionReject(t *testing.T) {
	for _, c := range []struct{ decl, arg, code string }{
		{"fn f(x:Int)->Int{return x;}", "1", "E1329"},
		{"fn f(x:Int in 1..2)->IntResult{return okInt(x);}", "1", "E1330"},
		{"task f(x:Int in 1..2)->Int{return x;}", "1", "E1401"},
		{"fn f(x:Int in 1..2)->Int{return x;}", "false", "E1301"},
		{"fn f(x:Int in 1..2)->Int{return x;}", "1,2", "E1308"},
		{"", "1", "E1207"},
	} {
		_, d := core.Analyze("edition 1;" + c.decl + "fn main()->IntResult{return admit(->f," + c.arg + ");}")
		if d == nil || d.Code != c.code {
			t.Fatal(c, d)
		}
	}
	p, _ := program(t, `edition 1;fn f(x:Int in 1..2)->Int{return x;}fn main()->IntResult ensures ok:match(result,.ok(n)->n>0,.err(code)->false);{return admit(->f,1);}`)
	if r := prove.Verify(p, "main"); r.Status != "proof_unknown" {
		t.Fatal(r)
	}
}
