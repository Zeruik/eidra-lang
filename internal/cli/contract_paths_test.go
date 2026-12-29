package cli

import (
	"fmt"
	"strings"
	"testing"

	"github.com/Zeruik/eidra-lang/internal/core"
)

func TestContractPaths(t *testing.T) {
	parse := func(s string) *core.Program {
		t.Helper()
		p, d := core.Analyze("edition 1;" + s)
		if d != nil {
			t.Fatal(d)
		}
		return p
	}
	const base = `
 module m {
  fn leaf(x:Int)->Bool{return x>0;}
  fn a(x:Int)->Bool{return x==0 || b(x);}
  fn b(x:Int)->Bool{return leaf(x) && a(x-1);}
  fn other(x:Int)->Bool{return x==0;}
 }
 fn f(x:Int)->Int
 requires pre:m.a(x);
 ensures unrelated:m.other(x);
 ensures short:m.a(x) || m.leaf(x);
 {return x;}`
	p := parse(base)
	changed := parse(strings.Replace(base, "x>0", "x>1", 1))
	r := contractPaths(p, changed)
	if r.Count != 2 || r.Paths[0].Kind != "requires" || r.Paths[0].Obligation != "f#pre" || strings.Join(r.Paths[0].Calls, "/") != "m.a/m.b/m.leaf" || strings.Join(r.Paths[1].Calls, "/") != "m.leaf" {
		t.Fatal(r)
	}
	if contractPaths(p, p).Count != 0 {
		t.Fatal("unchanged cycle marked")
	}
	// A deleted dependency appears only on the earlier side.
	dropped := parse("fn f(x:Int)->Int{return x;}")
	if contractPaths(p, dropped).Count != 3 || contractPaths(dropped, p).Count != 0 {
		t.Fatal("lost before/after distinction")
	}
	many := base
	for i := 0; i < 35; i++ {
		many += fmt.Sprintf("fn g%d(x:Int)->Int ensures ok:m.leaf(x);{return x;}", i)
	}
	capped := contractPaths(parse(many), changed)
	if capped.Count != 37 || len(capped.Paths) != 32 {
		t.Fatal(capped)
	}
}
