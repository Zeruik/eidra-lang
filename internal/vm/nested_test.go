package vm_test

import (
	"github.com/Zeruik/eidra-lang/internal/core"
	"strings"
	"testing"
)

func TestNestedSlotsAndEffects(t *testing.T) {
	src := `edition 1;
 task emit(n:Int)->Int{ show text(n); return n; }
 task main()->Record(a:Record(x:Int,y:Int),z:Record(y:Int,x:Int)){
   let row=record(z:record(y:emit(1),x:emit(2)),a:record(x:emit(3),y:emit(4)));
   assert order: row.z.x == 2 && row.a.y == 4;
   return row;
 }`
	formatted, d := core.Format(src)
	if d != nil {
		t.Fatal(d)
	}
	for _, s := range []string{src, formatted} {
		p, im := program(t, s)
		r := compare(t, p, im, 1000)
		if r.Err != nil || r.Value.String() != `{"a":{"x":3,"y":4},"z":{"x":2,"y":1}}` || r.Output != "1\n2\n3\n4\n" {
			t.Fatal(r)
		}
		for fuel := 1; fuel < r.Steps; fuel++ {
			cut := compare(t, p, im, fuel)
			if cut.Err == nil || cut.Err.Code != "E2001" {
				t.Fatal(fuel, cut)
			}
		}
	}
}

func TestExpandedShapeBudget(t *testing.T) {
	const seven = "record(a:1,b:2,c:3,d:4,e:5,f:6,g:7)"
	const eight = "record(a:1,b:2,c:3,d:4,e:5,f:6,g:7,h:8)"
	p, im := program(t, "edition 1;fn main()->Int{let x="+seven+";return record(a:x,b:x).b.g;}")
	if r := compare(t, p, im, 1000); r.Err != nil || r.Value.I != 7 {
		t.Fatal(r)
	}
	for _, tc := range []struct{ src, code string }{
		{"fn main()->Int{let x=" + seven + ";let y=" + eight + ";return record(a:x,b:y).b.g;}", "E1322"},
		{"fn main()->Record(a:Record(b:Record(c:Record(d:Int)))){return 0;}", "E1322"},
		{"fn main()->Int{let x=record(a:record(b:record(c:1)));return record(k:x).k.a.b.c;}", "E1322"},
		{"fn main()->Record(a:Record(a:Int,b:Int,c:Int,d:Int,e:Int,f:Int,g:Int,h:Int),b:Record(a:Int,b:Int,c:Int,d:Int,e:Int,f:Int,g:Int)){return 0;}", "E1322"},
		{"fn main()->Record(a:Record(b:Int)){return record(a:record(b:true));}", "E1301"},
		{"fn main()->Int{return record(a:record(b:1,b:2)).a.b;}", "E1120"},
		{"fn main()->Int{return record(a:record(x:[1])).a.x[0];}", "E1313"},
		{"task tick()->Int{return 1;} fn main()->Int{return record(a:record(x:tick())).a.x;}", "E1401"},
	} {
		if _, d := core.Analyze("edition 1;" + tc.src); d == nil || d.Code != tc.code {
			t.Fatal(tc, d)
		}
	}
	src := `edition 1; fn main()->Record(a:Record(x:Text),b:Record(x:Text)){let t=record(x:"` + strings.Repeat("a", 33000) + `");return record(a:t,b:t);}`
	p, im = program(t, src)
	if r := compare(t, p, im, 1000); r.Err == nil || r.Err.Code != "E2004" {
		t.Fatal("nested output budget")
	}
}

func TestNestedCollectionState(t *testing.T) {
	p, im := program(t, `edition 1;
 fn row(i:Int, n:Int)->Record(value:Record(n:Int),id:Int) {
   return record(id:n%2,value:record(n:n));
 }
 fn begin(k:Int)->Record(sum:Record(total:Int),id:Int) {
   return record(sum:record(total:0),id:k);
 }
 fn appendRow(s:Record(id:Int,sum:Record(total:Int)), r:Record(id:Int,value:Record(n:Int))) -> Record(sum:Record(total:Int),id:Int)
 ensures accumulated: result.sum.total==s.sum.total+r.value.n;
 {return record(id:s.id,sum:record(total:s.sum.total+r.value.n));}
 fn main()->List<Record(id:Int,sum:Record(total:Int))>{
   let rows=collect(-> row,[3,4,5]);
   return foldBy(.id,rows,begin,appendRow);
 }`)
	r := compare(t, p, im, 2000)
	if r.Err != nil || r.Value.String() != `[{"id":1,"sum":{"total":8}},{"id":0,"sum":{"total":4}}]` {
		t.Fatal(r)
	}
}
