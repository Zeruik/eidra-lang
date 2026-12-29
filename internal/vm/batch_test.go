package vm_test

import (
	"github.com/Zeruik/eidra-lang/internal/core"
	"github.com/Zeruik/eidra-lang/internal/prove"
	"strings"
	"testing"
)

func TestBatchFlow(t *testing.T) {
	for _, c := range []struct{ src, want, out, err string }{
		{`task once()->List<Int>{show "once";return [5,8,5];}
 fn row(i:Int,x:Int)->IntResult{return okInt(i+x);}
 task main()->Result<List<Int>>{return gather(->row,once());}`, `{"ok":[6,10,8]}`, "once\n", ""},
		{`fn row(i:Int,x:Int)->Result<Bool> requires safe:x!=3;{if x==2{fail "bad";}succeed false;}
 fn main()->Result<Text>{try items=gather(->row,[1,2,3]);succeed "wrong";}`, `{"error":"bad"}`, "", ""},
		{`fn row(i:Int,x:Int)->Result<Bool> requires safe:x!=3;{if x==2{fail "bad";}succeed false;}
 fn main()->Result<List<Bool>>{return gather(->row,[1,3,2]);}`, "", "", "E2101"},
		{`fn row(i:Int,x:Int)->Result<Text>{fail "bad";}
 fn id(i:Int,x:Int)->Int{return x;}
 fn keep(i:Int,x:Int)->Bool{return false;}
 fn main()->Result<List<Text>>{return gather(->row,collect(->id,[0],->keep));}`, `{"ok":[]}`, "", ""},
		{`fn gather(x:Int)->Int{return x;}fn main()->Result<List<Int>>{succeed [gather(3)];}`, `{"ok":[3]}`, "", ""},
		{`fn one()->Result<List<Bool>>{succeed [false,true];}fn main()->Bool{return valueOr(one(),[true])[1];}`, "true", "", ""},
	} {
		s := "edition 1;" + c.src
		formatted, d := core.Format(s)
		if d != nil {
			t.Fatal(d)
		}
		for _, src := range []string{s, formatted} {
			p, im := program(t, src)
			r := compare(t, p, im, 10000)
			if c.err != "" {
				if r.Err == nil || r.Err.Code != c.err {
					t.Fatal(r)
				}
			} else if r.Err != nil || r.Output != c.out || r.Value.String() != c.want {
				t.Fatal(src, r)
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

func TestBatchBounds(t *testing.T) {
	src := `edition 1;fn id(i:Int,x:Int)->IntResult{return okInt(x);}fn main()->Result<List<Int>>{return gather(->id,[`
	list := strings.Repeat("1,", core.MaxItems-1) + "1"
	p, im := program(t, src+list+"]);}")
	if r := compare(t, p, im, core.MaxSteps); r.Err != nil || len(r.Value.Payload().L) != core.MaxItems {
		t.Fatal(r.Err)
	}
	if _, d := core.Analyze(src + list + ",1]);}"); d == nil || d.Code != "E1109" {
		t.Fatal(d)
	}
	for _, n := range []int{core.MaxOutput - 11, core.MaxOutput - 10} {
		p, im = program(t, `edition 1;fn main()->Result<List<Text>>{succeed ["`+strings.Repeat("x", n)+`"];}`)
		r := compare(t, p, im, core.MaxSteps)
		if n == core.MaxOutput-11 {
			if r.Err != nil || len(r.Value.String()) != core.MaxOutput {
				t.Fatal(r.Err)
			}
		} else if r.Err == nil || r.Err.Code != "E2004" {
			t.Fatal("wrapper omitted")
		}
	}
	p, im = program(t, `edition 1;fn row(i:Int,x:Int)->Result<Bool>{succeed false;}fn main()->Int{var n=0;while n<20{let rows=gather(->row,[`+list+`]);set n=n+1;}return n;}`)
	if r := compare(t, p, im, core.MaxSteps); r.Err == nil || r.Err.Code != "E2002" {
		t.Fatal(r.Err)
	}
	p, im = program(t, `edition 1;fn row(i:Int,x:Int)->Result<Text>{succeed "`+strings.Repeat("<", 16000)+`";}fn main()->Result<List<Text>>{return gather(->row,[`+list+`]);}`)
	if r := compare(t, p, im, core.MaxSteps); r.Err == nil || r.Err.Code != "E2004" {
		t.Fatal(r.Err)
	}
}

func TestBatchReject(t *testing.T) {
	for _, c := range []struct{ decl, code string }{
		{"task row(i:Int,x:Int)->IntResult{return okInt(x);}", "E1401"},
		{"fn row(i:Int,x:Int)->Int{return x;}", "E1328"},
		{"fn row(i:Int,x:Int)->Result<List<Int>>{succeed [x];}", "E1328"},
		{"fn row(i:Int,x:Bool)->IntResult{return okInt(i);}", "E1328"},
	} {
		_, d := core.Analyze("edition 1;" + c.decl + "fn main()->Result<List<Int>>{return gather(->row,[1]);}")
		if d == nil || d.Code != c.code {
			t.Fatal(c, d)
		}
	}
	p, _ := program(t, `edition 1;fn row(i:Int,x:Int)->IntResult{return okInt(x);}fn main()->Bool ensures valid:result;{return isOk(gather(->row,[1]));}`)
	if r := prove.Verify(p, "main"); r.Status != "proof_unknown" {
		t.Fatal(r)
	}
}
