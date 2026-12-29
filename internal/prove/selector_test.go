package prove_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/Zeruik/eidra-lang/internal/kernel"
)

const selector = `edition 1;
fn pick<T:role>(x:T,y:T)->T{return y;}
fn adjust<T:role>(a:Result<T>,b:Result<T>,hold:Bool)->Result<T>
requires ready: !hold || isOk(a);
ensures keep: (!hold && isOk(a)) || result==a;
ensures replace: hold || !isOk(a) || result==b;
{
 if hold{return a;}
 try x=a;
 try y=b;
 succeed pick(x,y);
}`

func TestSelectorReplay(t *testing.T) {
	r := proof(t, selector)
	if r.Status != "proved-in-subset" || r.Size != 32 || r.Accepted != 24 || r.Rule != "finite-role-selector/1" {
		t.Fatal(r)
	}
	rec, d := kernel.Verify(selector, "adjust", r.Receipt)
	if d != nil || len(rec.Rows) != 32 {
		t.Fatal(d)
	}
	for _, s := range []string{"pick", "error(a)", "ok(0)", "adjust#keep", "-"} {
		changed := bytes.Replace(r.Receipt, []byte(s), []byte("!"), 1)
		if _, d = kernel.Verify(selector, "adjust", changed); d == nil {
			t.Fatal(s)
		}
	}
	for _, test := range [][4]string{
		{"return y;", "return x;", "adjust(ok(0), ok(1), false)", "adjust#replace"},
		{"try x=a;\n try y=b;", "try y=b;\n try x=a;", "adjust(error(a), error(b), false)", "adjust#keep"},
		{"if hold{return a;}", "if hold{return b;}", "adjust(ok(0), ok(1), true)", "adjust#keep"},
	} {
		src := strings.Replace(selector, test[0], test[1], 1)
		p := proof(t, src)
		if p.Status != "counterexample" || p.Counterexample.Call != test[2] || p.Diagnostic.Obligation != test[3] || p.Receipt != nil {
			t.Fatal(p)
		}
		if kernel.ConfirmSelectorFailure(src, "adjust", p.Checked, test[3]) || kernel.ConfirmSelectorFailure(src, "adjust", p.Checked-1, test[3]+"x") {
			t.Fatal("accepted different failure")
		}
		if _, d := kernel.Verify(src, "adjust", r.Receipt); d == nil || d.Obligation != test[3] {
			t.Fatal(d)
		}
	}
}

func TestSelectorBoundaries(t *testing.T) {
	flags := func(n int) string {
		s := "hold:Bool"
		for i := 1; i < n; i++ {
			s += fmt.Sprintf(",f%d:Bool", i)
		}
		return strings.Replace(selector, "hold:Bool", s, 1)
	}
	exact := flags(8)
	if r := proof(t, exact); r.Status != "proved-in-subset" || r.Size != 4096 || r.Accepted != 3072 {
		t.Fatal(r.Status, r.Diagnostic)
	}
	for _, s := range []string{
		flags(9), strings.Replace(exact, "requires ready:", "requires ready:"+strings.Repeat("(true && true && true) && ", 40), 1),
		strings.Replace(selector, "return y;", "if false {return x;} return y;", 1),
		strings.Replace(selector, "return y;", "return pick(x,y);", 1),
		strings.Replace(selector, "!hold || isOk(a)", "false", 1),
		strings.Replace(selector, "!hold || isOk(a)", "hold && isOk(a)", 1),
		strings.Replace(selector, "!hold || isOk(a)", "isOk(a) && isOk(b)", 1),
		strings.Replace(selector, "try y=b", "try y=a", 1),
		strings.Replace(selector, "pick(x,y)", "pick(x,x)", 1),
		strings.Replace(selector, "requires ready: !hold || isOk(a);", "", 1),
		strings.Replace(selector, "result==b", "result==b || errorCode(b)==\"b\"", 1),
		strings.Replace(selector, "if hold", "if false {return a;} if hold", 1),
	} {
		p := proof(t, s)
		if p.Status != "proof_unknown" || p.Receipt != nil || p.Counterexample != nil {
			t.Fatal(p.Status, s)
		}
		if _, d := kernel.Verify(s, "adjust", nil); d == nil {
			t.Fatal("admitted", s)
		}
	}
}
