package vm_test

import (
	"strings"
	"testing"

	"github.com/Zeruik/eidra-lang/internal/core"
)

const boxed = stockRoles + `
 export type Row=Record(key:Int,n:Count);
 export type Hidden=Record(v:Hold);
 fn row(k:Int,n:Int)->Row{return record(n:make(n),key:k);}
 fn init(k:Int)->Row{return row(k,0);}
 fn step(a:Row,b:Row)->Row{return row(a.key,read(a.n)+read(b.n));}
 fn total(xs:List<Row>)->Int{return read(xs[0].n);}
 }`

func TestRoleFields(t *testing.T) {
	src := boxed + `
 fn main()->Int{
  let rows=collect(->stock.row,[4,5]);
  let more=push(rows,stock.row(1,7));
  return stock.total(foldBy(.key,more,stock.init,stock.step));
 }`
	formatted, d := core.Format(src)
	if d != nil {
		t.Fatal(d)
	}
	for _, s := range []string{src, formatted} {
		p, im := program(t, s)
		r := compare(t, p, im, core.MaxSteps)
		if r.Err != nil || r.Value.String() != "11" {
			t.Fatal(r)
		}
		for i := 1; i < r.Steps; i++ {
			cut := compare(t, p, im, i)
			if cut.Err == nil || cut.Err.Code != "E2001" {
				t.Fatal(i, cut)
			}
		}
	}
}

func TestRoleFieldErrors(t *testing.T) {
	for body, code := range map[string]string{
		"fn main()->Result<List<stock.Row>>{fail \"bad\";}":                                         "E1335",
		"fn main()->stock.Hidden{return record(v:1);}":                                              "E1335",
		"fn f(x:stock.Hidden)->Int{return x.v;}":                                                    "E1301",
		"fn f(x:stock.Hidden)->Int{return unwrap(->stock.Hold,x.v);}":                               "E1212",
		"fn f(x:stock.Row)->Int{return unwrap(->stock.Count,x.n);}":                                 "E1334",
		"fn f()->stock.Row{return record(n:1,key:0);}":                                              "E1301",
		"module other{type Count=distinct Int;fn f(n:Count)->stock.Row{return record(key:1,n:n);}}": "E1301",
		"fn f(x:stock.Row)->Int{return len(foldBy(.n,[x],stock.init,stock.step));}":                 "E1315",
		"fn f(x:stock.Row)->Int{let z=record(c:record(b:record(a:x)));return 1;}":                   "E1322",
	} {
		_, d := core.Analyze(boxed + body)
		if d == nil || d.Code != code {
			t.Errorf("%s expected %s got %v", body, code, d)
		}
	}
}

func TestRoleEnvelope(t *testing.T) {
	src := boxed + `
 fn retype(x:Result<List<Record(row:stock.Row)>>)->Result<List<Record(row:Record(key:Int,n:Int))>>{return x;}
 `
	_, d := core.Analyze(src)
	if d == nil || d.Code != "E1301" || !strings.Contains(d.Message, "value.ok[].row.n") || src[d.Span.Start:d.Span.End] != "x" {
		t.Fatal(d)
	}
	typ := core.Type("Result<List<Record(row:Record(key:Int,n:stock.Count))>>")
	if got := typ.Representation(); got != "Result<List<Record(row:Record(key:Int,n:Int))>>" || got.Representation() != got {
		t.Fatal(got)
	}
}
