package vm_test

import (
	"strings"
	"testing"

	"github.com/Zeruik/eidra-lang/internal/core"
	"github.com/Zeruik/eidra-lang/internal/ir"
	"github.com/Zeruik/eidra-lang/internal/prove"
)

const shared = checkedCount + `
 export type Second=distinct Int;
 fn second(n:Int)->Second{return wrap(->Second,n);}
 fn readSecond(x:Second)->Int{return unwrap(->Second,x);}
 }
 fn echo<T: role>(x:T)->T{let saved:T=x;return saved;}
 fn one<T: role>(x:T)->Result<T>{succeed echo(x);}
 fn revise<T: role>(xs:List<T>,patch:Result<T>)->Result<List<T>>{
  if len(xs)>=4096{fail "full";}
  try v=patch;
  succeed push(xs,v);
 }
 fn merge<T: role>(base:Result<List<T>>,patch:Result<T>)->Result<List<T>>{
  try xs=base;
  return revise(xs,patch);
 }
`

func TestRoleParameterShared(t *testing.T) {
	src := shared + `
 fn check(i:Int in 0..4)->Int ensures id:result==i;{return stock.read(echo(stock.make(i)));}
 fn main()->Int{
 let a=stock.make(3);
 let b=stock.second(7);
 let left=revise(xs=[a],patch=one(a));
 let right=revise([b],one(b));
 return stock.read(valueOr(left,[a])[1])*10+stock.readSecond(valueOr(right,[b])[1]);
 }`
	formatted, d := core.Format(src)
	if d != nil || !strings.Contains(formatted, "fn revise<T: role>(") {
		t.Fatal(d, formatted)
	}
	again, d := core.Format(formatted)
	if d != nil || again != formatted {
		t.Fatal(d, again)
	}
	for _, s := range []string{src, formatted} {
		p, im := program(t, s)
		r := compare(t, p, im, core.MaxSteps)
		if r.Err != nil || r.Value.I != 37 {
			t.Fatal(r)
		}
		for i := 1; i < r.Steps; i++ {
			cut := compare(t, p, im, i)
			if cut.Err == nil || cut.Err.Code != "E2001" {
				t.Fatal(i, cut)
			}
		}
		n := 0
		for _, f := range ir.Lower(p).Functions {
			if f.Name == "revise" {
				n++
				if f.Slots[0] != "List<Int>" || f.Slots[1] != core.IntResult || f.Result != "Result<List<Int>>" {
					t.Fatal(f)
				}
			}
			for _, op := range f.Code {
				if op.Type.ContainsRole() {
					t.Fatal(op)
				}
			}
		}
		if n != 1 || p.ByName["revise"].Return != "Result<List<T>>" {
			t.Fatal("specialized declaration", n)
		}
		for _, name := range []string{"check", "revise"} {
			if proof := prove.Verify(p, name); proof.Status != "proof_unknown" {
				t.Fatal(proof)
			}
		}
	}
}

func TestRoleParameterQualifiedT(t *testing.T) {
	src := shared + `
    module T {
      export type T = distinct Int;
      fn make(i:Int)->T{return wrap(->T,i);}
      fn read(x:T)->Int{return unwrap(->T,x);}
    }
    fn keep<T:role>(other:T.T, x:T)->T.T{return other;}
    fn main()->Int{return T.read(keep(T.make(9), stock.make(4)));}
    `
	p, im := program(t, src)
	r := compare(t, p, im, core.MaxSteps)
	if r.Err != nil || r.Value.I != 9 {
		t.Fatal(r)
	}
	if p.ByName["keep"].Return != "T.T" {
		t.Fatal("captured qualified type")
	}
}

func TestRoleParameterRejected(t *testing.T) {
	for s, code := range map[string]string{
		"fn main<T:role>(a:T)->Int{return 1;}":                                              "E1336",
		"task f<T:role>(a:T)->Int{return 1;}":                                               "E1336",
		"fn f<U:role>(a:U)->U{return a;}":                                                   "E1336",
		"fn f<T:role>(n:Int)->T{return n;}":                                                 "E1336",
		"module m{type T=Int;fn f<T:role>(a:T)->T{return a;}}":                              "E1336",
		"fn f(a:Int)->Int{return echo(a);}":                                                 "E1337",
		"fn f()->Int{return echo(record(x:1)).x;}":                                          "E1337",
		"fn f()->Int{return len(revise([1],okInt(2)));}":                                    "E1337",
		"fn f<T:role>(v:T)->Int{return unwrap(->T,v);}":                                     "E1338",
		"module T{fn f<T:role>(v:T)->T{return wrap(->T,0);}}":                               "E1338",
		"fn f<T:role>(v:T)->Int{return stock.read(v);}":                                     "E1301",
		"fn f<T:role>(v:T)->T{return stock.make(0);}":                                       "E1301",
		"fn f<T:role>(v:T)->Bool{return v==v;}":                                             "E1307",
		"fn f<T:role>(v:T)->Text{return text(v);}":                                          "E1310",
		"fn f<T:role>(v:T)->Int{return record(x:v).x;}":                                     "E1338",
		"fn f<T:role>(v:T)->Record(x:T){return record(x:v);}":                               "E1338",
		"fn f()->Int{return len(collect(->echo,[1]));}":                                     "E1338",
		"fn f()->Int{return len(errorCode(admit(->echo,1)));}":                              "E1338",
		"fn f(v:T)->Int{return 0;}":                                                         "E1211",
		"fn f()->Int{return len(errorCode(revise([stock.make(2)],one(stock.second(1)))));}": "E1301",
		"module foreign{export type Count=distinct Int;}fn f(x:foreign.Count)->Int{return len(errorCode(revise([x],one(stock.make(1)))));}": "E1301",
		"fn f()->Int{return stock.read(echo(wrong=stock.make(1)));}":                                                                        "E1332",
	} {
		_, d := core.Analyze(shared + s)
		if d == nil || d.Code != code {
			t.Errorf("%s expected %s got %v", s, code, d)
		}
	}
}

func TestRoleParameterOrder(t *testing.T) {
	const start = shared + `
 task base()->Result<List<stock.Count>>{show "base";fail "earlier";}
 task patch()->stock.Checked{show "patch";fail "later";}
 task trap()->stock.Checked{show "trap";return stock.parse(1/0);}
 `
	for _, name := range []string{"patch", "trap"} {
		p, im := program(t, start+"task main()->Text{return errorCode(merge(base(),"+name+"()));}")
		r := compare(t, p, im, core.MaxSteps)
		if name == "patch" && (r.Err != nil || r.Value.S != "earlier" || r.Output != "base\npatch\n") {
			t.Fatal(r)
		}
		if name == "trap" && (r.Err == nil || r.Err.Phase != "runtime") {
			t.Fatal(r)
		}
	}
}

func TestRoleParameterCapacity(t *testing.T) {
	for _, n := range []int{4095, 4096} {
		for _, patch := range []string{"-1", "2"} {
			list := strings.Repeat("x,", n-1) + "x"
			p, im := program(t, shared+"fn main()->Text{let x=stock.make(1);let ys=["+list+"];let r=revise(ys,stock.parse("+patch+"));return match(r,.ok(z)->text(len(z)-len(ys)),.err(e)->e);}")
			r := compare(t, p, im, core.MaxSteps)
			want := "1"
			if patch == "-1" {
				want = "negative"
			}
			if n == 4096 {
				want = "full"
			}
			if r.Err != nil || r.Value.S != want {
				t.Fatal(n, patch, r)
			}
		}
	}
}
