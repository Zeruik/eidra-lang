package vm_test

import (
	"testing"

	"github.com/Zeruik/eidra-lang/internal/core"
	"github.com/Zeruik/eidra-lang/internal/prove"
)

const stockRoles = "edition 1;module stock { export type Count = distinct Int; export type Alias = Count; type Hold = distinct Int; fn make(n:Int)->Count{return wrap(->Alias,n);} fn read(n:Alias)->Int{return unwrap(->Count,n);} "

func TestRoleBoundaries(t *testing.T) {
	for src, code := range map[string]string{
		"fn f(x:Count)->Int{return x;}}":                                                               "E1301",
		"fn f(x:Count)->Int{return x+1;}}":                                                             "E1301",
		"fn f(x:Count)->Bool{return x==x;}}":                                                           "E1307",
		"fn f()->Count{return 1;}}":                                                                    "E1301",
		"fn f(x:Hold)->Int{return unwrap(->Count,x);}}":                                                "E1301",
		"fn f(x:Count)->Count{return wrap(->Count,x);}}":                                               "E1301",
		"type Plain=Int;fn f()->Int{return wrap(->Plain,2);}}":                                         "E1334",
		"fn f(x:Count in 1..2)->Int{return 1;}}":                                                       "E1104",
		"fn f(x:Record(n:Count))->Int{return 1;}}":                                                     "E1313",
		"fn f(x:List<Count>)->Int{return 1;}}":                                                         "E1107",
		"fn f()->Result<Result<Count>>{fail \"e\";}}":                                                  "E1325",
		"fn f(x:Int in 1..2)->Result<Count>{succeed make(x);}fn g()->IntResult{return admit(->f,1);}}": "E1330",
		"}fn main()->stock.Count{return stock.make(1);}":                                               "E1335",
		"}fn f(x:stock.Hold)->Int{return 1;}":                                                          "E1212",
		"}module other{type Alias=stock.Count;fn f()->Alias{return wrap(->Alias,1);}}":                 "E1334",
		"}module other{export type Count=distinct Int;fn f(x:Count)->Int{return stock.read(x);}}":      "E1301",
		"}fn f(x:stock.Alias)->Int{return unwrap(->stock.Count,x);}":                                   "E1334",
		"task take()->Int{return 1;}fn f()->Count{return wrap(->Count,take());}}":                      "E1401",
		"fn f(x:Count,y:Hold)->Int{var u=x;set u=y;return 1;}}":                                        "E1301",
	} {
		_, d := core.Analyze(stockRoles + src)
		if d == nil || d.Code != code {
			t.Errorf("%s: want %s got %v", src, code, d)
		}
	}
}

func TestRoleExecution(t *testing.T) {
	src := stockRoles + `
 task sample()->Int {show "once";return 7;}
 task get()->Count {return wrap(->Count,sample());}
 fn plus(x:Count,n:Int in 1..4)->Int{return read(x)+n;}
 fn identity(n:Int in 1..3)->Int ensures same:result==n;{return unwrap(->Count,wrap(->Count,n));}
 }
 fn wrap(n:Int)->Int{return n;}
 task main()->IntResult{
 let saved:stock.Alias=stock.get();
 let item=match(okInt(1),.ok(i)->saved,.err(e)->stock.make(0));
 return admit(->stock.plus,x=item,n=wrap(3));
 }`
	formatted, d := core.Format(src)
	if d != nil {
		t.Fatal(d)
	}
	for _, s := range []string{src, formatted} {
		p, im := program(t, s)
		r := compare(t, p, im, core.MaxSteps)
		if r.Err != nil || r.Output != "once\n" || r.Value.String() != "ok(10)" {
			t.Fatal(r)
		}
		for i := 1; i < r.Steps; i++ {
			cut := compare(t, p, im, i)
			if cut.Err == nil || cut.Err.Code != "E2001" {
				t.Fatal(i, cut)
			}
		}
		if proof := prove.Verify(p, "stock.identity"); proof.Status != "proof_unknown" {
			t.Fatal(proof)
		}
	}
}
