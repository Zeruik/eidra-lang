package vm_test

import (
	"fmt"
	"strings"
	"testing"

	bc "github.com/Zeruik/eidra-lang/internal/bytecode"
	"github.com/Zeruik/eidra-lang/internal/core"
	"github.com/Zeruik/eidra-lang/internal/ref"
	"github.com/Zeruik/eidra-lang/internal/value"
	"github.com/Zeruik/eidra-lang/internal/vm"
	"reflect"
)

const reducers = `edition 1;
fn first(k: Int) -> Record(id:Int,count:Int){return record(count:0,id:k);}
fn add(a: Record(count:Int,id:Int), row:Record(id:Int)) -> Record(id:Int,count:Int)
requires same: row.id==a.id;
ensures next: result.count==a.count+1;
{return record(id:row.id,count:a.count+1);}
`

func TestFoldContractsAndInterruption(t *testing.T) {
	src := reducers + `
 task input() -> List<Record(id:Int)> {
 show "once";
 return [record(id:-7),record(id:0),record(id:-7)];
 }
 task main()->Int {return foldBy(.id,input(),first,add)[0].count;}`
	formatted, d := core.Format(src)
	if d != nil {
		t.Fatal(d)
	}
	twice, d := core.Format(formatted)
	if d != nil || formatted != twice {
		t.Fatal("format changed tokens")
	}
	p, im := program(t, formatted)
	r := compare(t, p, im, 1000)
	if r.Err != nil || r.Output != "once\n" || r.Value.I != 2 {
		t.Fatal(r)
	}
	for n := 1; n < r.Steps; n++ {
		stop := compare(t, p, im, n)
		if stop.Err == nil || stop.Err.Code != "E2001" || stop.Output != "" {
			t.Fatalf("fuel %d: %+v", n, stop)
		}
	}
	f := im.ByName["main"]
	for i := 0; i < len(f.Code); i += bc.Width {
		if f.Code[i] == bc.Fold {
			f.Code[i+1] = 99
			if _, _, d := bc.Decode(bc.Encode(formatted, im)); d == nil || d.Code != "E3200" {
				t.Fatal("changed slot accepted")
			}
			return
		}
	}
	t.Fatal("missing fold instruction")
}

func TestFoldBooleanAndKeyFailure(t *testing.T) {
	base := strings.ReplaceAll(reducers, "id:Int", "id:Bool")
	base = strings.Replace(base, "k: Int", "k: Bool", 1) + `
 task main()->Int{
 show "pending";
 let xs=foldBy(.id,[record(id:false),record(id:true),record(id:false)],first,add);
 return xs[0].count;
 }`
	for _, bad := range []bool{false, true} {
		src := base
		if bad {
			src = strings.Replace(src, "id:row.id", "id:!row.id", 1)
		}
		p, im := program(t, src)
		r := compare(t, p, im, 1000)
		if bad {
			if r.Err == nil || r.Err.Code != "E2212" || r.Output != "" || src[r.Err.Span.Start:r.Err.Span.End] != "id" {
				t.Fatal(r)
			}
		} else if r.Err != nil || r.Value.I != 2 {
			t.Fatal(r)
		}
	}
}

func TestFoldBoundedRows(t *testing.T) {
	// Exercise the interpreter API at the list limit without exceeding the source token budget.
	p, im := program(t, reducers+`
 fn count(rows:List<Record(id:Int)>)->Int
 ensures exact: result==len(foldBy(.id,rows,first,add));
 {return len(foldBy(.id,rows,first,add));}`)
	typ := p.ByName["count"].Params[0].Type
	rows := value.Value{T: typ}
	for i := 0; i < core.MaxItems; i++ {
		rows.L = append(rows.L, value.Value{T: typ.Item(), L: []value.Value{value.Int(int64(i))}})
	}
	for _, n := range []int{0, 1, core.MaxItems} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			args := []value.Value{{T: typ, L: rows.L[:n]}}
			a, b := ref.Run(p, "count", args, core.MaxSteps), vm.Run(im, "count", args, core.MaxSteps)
			if !reflect.DeepEqual(a, b) || a.Err != nil || a.Value.I != int64(n) {
				t.Fatalf("%+v / %+v", a, b)
			}
		})
	}
}
