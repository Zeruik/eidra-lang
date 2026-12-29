package vm_test

import (
	"testing"

	"github.com/Zeruik/eidra-lang/internal/core"
	"github.com/Zeruik/eidra-lang/internal/prove"
)

const checkedCount = stockRoles + `
 export type Checked=Result<Alias>;
 fn parse(n:Int)->Checked {if n<0{fail "negative";} succeed make(n);}
 fn grant(n:Int in 0..9)->Count {return make(n);}
 fn get(n:Int)->Checked {return admit(-> grant,n);}
 fn accept(x:Checked)->Result<Count>{return x;}
`

func TestCheckedRoleBoundary(t *testing.T) {
	for src, code := range map[string]string{
		"fn f()->IntResult{return parse(1);}}":                                                        "E1301",
		"fn f()->Checked{return okInt(2);}}":                                                          "E1301",
		"fn f()->Checked{succeed 2;}}":                                                                "E1301",
		"fn f()->Checked{succeed wrap(->Hold,1);}}":                                                   "E1301",
		"fn f()->Count{return valueOr(parse(1),0);}}":                                                 "E1301",
		"fn f()->Checked{return wrap(->Checked,3);}}":                                                 "E1334",
		"fn f()->Int{return unwrap(->Checked,parse(1));}}":                                            "E1334",
		"fn f(x:List<Checked>)->Int{return 1;}}":                                                      "E1107",
		"fn f(x:Record(a:Checked))->Int{return 1;}}":                                                  "E1313",
		"fn f(x:Result<Checked>)->Int{return 1;}}":                                                    "E1325",
		"fn f(i:Int,x:Int)->Checked{return parse(x);}fn g()->Int{let xs=gather(->f,[1]);return 1;}}":  "E1328",
		"}fn main()->stock.Checked{return stock.parse(1);}":                                           "E1335",
		"}module other{type Local=stock.Alias;fn f()->stock.Checked{succeed wrap(->Local,3);}}":       "E1334",
		"}fn f()->IntResult{try x=stock.parse(3);succeed unwrap(->stock.Count,x);}":                   "E1334",
		"}module other{export type Count=distinct Int;fn f()->Result<Count>{return stock.parse(3);}}": "E1301",
	} {
		_, d := core.Analyze(checkedCount + src)
		if d == nil || d.Code != code {
			t.Errorf("%s want %s got %v", src, code, d)
		}
	}
}

func TestCheckedRoleFlow(t *testing.T) {
	const fixture = checkedCount + `
 fn loose(n:Int in 0..2)->Int ensures same:result==n;{
 return match(parse(n),.ok(x)->read(x),.err(reason)->0);}
 }
 task fallback()->stock.Count{show "fallback";return stock.make(9);}
 task next()->stock.Checked{show "next";return stock.parse(4);}
 task relay(n:Int)->stock.Checked{try v=stock.accept(stock.get(n));try w=next();succeed v;}
 `
	for _, tc := range []struct{ body, want, out string }{
		{`return stock.read(valueOr(relay(7),fallback()));`, "7", "next\nfallback\n"},
		{`return stock.read(valueOr(relay(10),fallback()));`, "9", "fallback\n"},
		{`return match(relay(1),.ok(v)->stock.read(v),.err(code)->1/0);`, "1", "next\n"},
		{`return match(relay(10),.ok(v)->1/0,.err(code)->len(code));`, "8", ""},
		{`return len(errorCode(stock.parse(-1)));`, "8", ""},
	} {
		src := fixture + "task main()->Int{" + tc.body + "}"
		p, im := program(t, src)
		r := compare(t, p, im, core.MaxSteps)
		if r.Err != nil || r.Output != tc.out || r.Value.String() != tc.want {
			t.Fatal(tc, r)
		}
		for i := 1; i < r.Steps; i++ {
			cut := compare(t, p, im, i)
			if cut.Err == nil || cut.Err.Code != "E2001" {
				t.Fatal(i, cut)
			}
		}
		if proof := prove.Verify(p, "stock.loose"); proof.Status != "proof_unknown" {
			t.Fatal(proof)
		}
	}
}
