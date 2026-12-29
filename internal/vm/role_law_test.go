package vm_test

import (
	"strings"
	"testing"

	"github.com/Zeruik/eidra-lang/internal/core"
)

func TestRoleLawScope(t *testing.T) {
	for decl, want := range map[string]string{
		"fn f<T:role>(x:T)->T requires a:x==x;{return x;}":                                            "E1307",
		"fn f<T:role>(x:T)->T ensures a:result==x;{assert b:x==x;return x;}":                          "E1307",
		"fn f<T:role>(x:T)->Bool{return x!=x;}":                                                       "E1307",
		"fn f<T:role>(x:T)->T ensures a:x==stock.make(0);{return x;}":                                 "E1301",
		"fn f<T:role>(x:T)->T ensures a:[x]==[stock.make(0)];{return x;}":                             "E1301",
		"fn f<T:role>(x:T)->T ensures a:[1]==[1];{return x;}":                                         "E1307",
		"fn f<T:role>(x:T)->T ensures a:stock.make(0)==stock.make(0);{return x;}":                     "E1307",
		"fn f<T:role>(x:T)->T ensures a:okInt(2)==okInt(2);{return x;}":                               "E1307",
		"fn f<T:role>(x:T)->T ensures a:result<x;{return x;}":                                         "E1301",
		"fn f<T:role>(x:T)->T ensures a:result==x;{return x;}fn g(x:stock.Count)->Bool{return x==x;}": "E1307",
	} {
		if _, d := core.Analyze(shared + decl); d == nil || d.Code != want {
			t.Errorf("%s: %v", decl, d)
		}
	}
}

func TestRoleLawResults(t *testing.T) {
	for _, shape := range []string{"T", "List<T>"} {
		for _, pair := range [][2]string{{"1", "1"}, {"1", "2"}, {"1", "-1"}, {"-1", "1"}, {"-1", "-1"}, {"-1", "-2"}} {
			for _, op := range []string{"==", "!="} {
				payload := "x"
				if shape != "T" {
					payload = "[x,x]"
				}
				src := shared + "fn sample<T:role>(x:T,k:Int)->Result<" + shape + ">{if k == -1 {fail \"first\";}if k == -2 {fail \"second\";}succeed " + payload + ";}" +
					"fn review<T:role>(a:Result<" + shape + ">,b:Result<" + shape + ">)->Result<" + shape + "> ensures same:result" + op + "b;{try x=a;succeed x;}" +
					"fn main()->Int{let r=review(sample(stock.make(" + pair[0] + ")," + pair[0] + "),sample(stock.make(" + pair[1] + ")," + pair[1] + "));return 0;}"
				p, im := program(t, src)
				r := compare(t, p, im, core.MaxSteps)
				ok := (pair[0] == pair[1]) == (op == "==")
				if ok != (r.Err == nil) || (!ok && (r.Err.Code != "E2101" || r.Err.Obligation != "review#same")) {
					t.Fatal(shape, pair, op, r.Err)
				}
			}
		}
	}
}

func TestRoleLawListBudget(t *testing.T) {
	for _, n := range []int{1, 4096} {
		list := strings.Repeat("x,", n-1) + "y"
		src := shared + "fn keep<T:role>(a:List<T>,b:List<T>)->List<T> ensures order:result==a;{return b;}fn main()->Int{let x=stock.make(1);let y=stock.make(2);let xs=[" + list + "];return len(keep(xs,xs));}"
		p, im := program(t, src)
		r := compare(t, p, im, core.MaxSteps)
		if r.Err != nil || r.Value.I != int64(n) {
			t.Fatal(r)
		}
		for _, fuel := range []int{r.Steps - 1, r.Steps} {
			cut := compare(t, p, im, fuel)
			if fuel < r.Steps && (cut.Err == nil || cut.Err.Code != "E2001") {
				t.Fatal(cut)
			}
			if fuel == r.Steps && cut.Err != nil {
				t.Fatal(cut)
			}
		}
		// Same instruction shape with scalar equality. Only the scan adds fuel.
		q, j := program(t, strings.Replace(src, "result==a", "1==1", 1))
		control := compare(t, q, j, core.MaxSteps)
		if control.Err != nil || r.Steps-control.Steps != n || r.Alloc != control.Alloc {
			t.Fatal(n, r.Steps, control.Steps)
		}
	}
	for _, bad := range []string{"[y,x,x]", "[x,x,y]", "[x,y]"} {
		p, im := program(t, shared+"fn f<T:role>(a:List<T>,b:List<T>)->List<T> ensures order:result==a;{return b;}fn main()->Int{let x=stock.make(1);let y=stock.make(2);return len(f([x,y,x],"+bad+"));}")
		if r := compare(t, p, im, core.MaxSteps); r.Err == nil || r.Err.Obligation != "f#order" {
			t.Fatal(bad, r)
		}
	}
}
