package prove_test

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"

	bc "github.com/Zeruik/eidra-lang/internal/bytecode"
	"github.com/Zeruik/eidra-lang/internal/core"
	"github.com/Zeruik/eidra-lang/internal/kernel"
	"github.com/Zeruik/eidra-lang/internal/linker"
	"github.com/Zeruik/eidra-lang/internal/prove"
	"github.com/Zeruik/eidra-lang/internal/ref"
	"github.com/Zeruik/eidra-lang/internal/value"
	"github.com/Zeruik/eidra-lang/internal/vm"
	"github.com/Zeruik/eidra-lang/internal/witness"
)

func TestConsumerProjection(t *testing.T) {
	files := map[string]string{}
	for _, name := range []string{"queue", "routing", "deposit"} {
		data, err := os.ReadFile("../../examples/returns/" + name + ".eidra")
		if err != nil {
			t.Fatal(err)
		}
		files[name] = string(data)
	}
	graph, issue := linker.Link("queue", files)
	if issue != nil {
		t.Fatal(issue)
	}
	const target = "routing.review"
	p := graph.AST
	r := prove.Verify(p, target)
	if r.Status != "proved-in-subset" || r.Rule != witness.ConsumerRule || r.Size != 2772 || r.Accepted != 2688 {
		t.Fatal(r.Diagnostic)
	}
	rec, d := kernel.Verify(p.Source, target, r.Receipt)
	if d != nil {
		t.Fatal(d)
	}
	if rec.Dependency.ReceiptDigest != prove.Verify(p, "deposit.refund").ReceiptDigest {
		t.Fatal("wrong child")
	}
	_, image, d := bc.Decode(bc.Encode(p.Source, bc.Compile(p)))
	if d != nil {
		t.Fatal(d)
	}
	for i, row := range rec.Rows {
		n, day, bad, held := i/132, i/4%33-1, i&2 != 0, i&1 != 0
		args := []value.Value{value.Int(int64(n)), value.Int(int64(day)), value.Bool(bad), value.Bool(held)}
		a, b := ref.Run(p, target, args, 2000), vm.Run(image, target, args, 2000)
		if !reflect.DeepEqual(a, b) {
			t.Fatal(i, a, b)
		}
		j := rec.Dependency.Indices[i]
		if day < 0 {
			if j != -1 || row != "-" || a.Err == nil || a.Err.Code != "E2101" {
				t.Fatal(i, j, row, a)
			}
			continue
		}
		expected := n != 0 && (day == 31 || held && (bad || n > 9))
		if j != (day+1)*42+n*2+i/2%2 || a.Err != nil || a.Value.B != expected || row != a.Value.String() {
			t.Fatal(i, j, row, a)
		}
	}
	for _, mutate := range []func(*witness.Dependency){
		func(e *witness.Dependency) { e.Indices[4]++ },
		func(e *witness.Dependency) { e.Indices[0] = 0 },
		func(e *witness.Dependency) { e.Indices = e.Indices[1:] },
		func(e *witness.Dependency) { e.Function = "other" },
		func(e *witness.Dependency) { e.ReceiptDigest = r.ReceiptDigest },
	} {
		var bad witness.Receipt
		if err := json.Unmarshal(r.Receipt, &bad); err != nil {
			t.Fatal(err)
		}
		mutate(bad.Dependency)
		if _, d := kernel.Verify(p.Source, target, bad.Bytes()); d == nil {
			t.Fatal("accepted changed projection")
		}
	}
}

const smallConsumer = `edition 1;
fn leaf(x:Int in -1..2)->IntResult
requires valid:x>=0;
ensures out:match(result,.ok(n)->n==x,.err(c)->c=="zero");
{if x==0{return errInt("zero");}return okInt(x);}
fn use(x:Int in -1..2)->Int
requires guard:x>=0;
ensures answer:result==x;
{return match(leaf(x),.err(c)->0,.ok(n)->n+0/x);}`

func TestConsumerGuards(t *testing.T) {
	for _, tc := range [][3]string{
		{"", "", "proved-in-subset"},
		{"requires guard:x>=0;", "", "counterexample"},
		{"use(x:Int in -1..2)", "use(x:Int in 0..3)", "counterexample"},
		{"guard:x>=0", "guard:x>0", "proof_unknown"},
		{"leaf(x)", "leaf(x+0)", "proof_unknown"},
		{"n+0/x", "n+1/x", "counterexample"},
		{"n+0/x", "1/(x-1)", "counterexample"},
		{"answer:result==x", "answer:true", "proved-in-subset"},

		{"n==x", "n!=x", "proof_unknown"},
		{"c==\"zero\"", "len(c)==4", "proof_unknown"},
		{"c)->0", "c)->len(c)", "proof_unknown"},
		{"use(x:Int in -1..2)", "use(x:Int in 0..4096)", "proof_unknown"},
	} {
		src := strings.Replace(smallConsumer, tc[0], tc[1], 1)
		p, d := core.Analyze(src)
		if d != nil {
			t.Fatal(tc, d)
		}
		r := prove.Verify(p, "use")
		if r.Status != tc[2] {
			t.Fatal(tc, r.Status, r.Diagnostic)
		}
		if tc[2] != "proved-in-subset" {
			if len(r.Receipt) != 0 {
				t.Fatal(tc)
			}
			if _, err := kernel.Verify(src, "use", nil); err == nil || strings.Contains(err.Message, "canonical rows") {
				t.Fatal(tc, err)
			}
		}
	}
}
func TestConsumerBudgetAndRepetition(t *testing.T) {
	const src = `edition 1;
 fn leaf(a:Bool,b:Bool)->IntResult
 ensures out:match(result,.ok(n)->n==1,.err(c)->c=="no");
 {if a && b {return okInt(1);}return errInt("no");}
 fn use(x:Bool,y:Int in 0..2047)->Bool
 ensures answer:result==x;
 {return match(leaf(x,x),.ok(n)->n==1,.err(c)->false);}`
	for _, large := range []bool{false, true} {
		s := src
		if large {
			var checks strings.Builder
			for i := 0; i < 90; i++ {
				fmt.Fprintf(&checks, "assert check%d:a==a;", i)
			}
			s = strings.Replace(s, "if a", checks.String()+"if a", 1)
		}
		p, d := core.Analyze(s)
		if d != nil {
			t.Fatal(d)
		}
		r := prove.Verify(p, "use")
		if large {
			if r.Status != "proof_unknown" || r.Checked != 0 || !strings.Contains(r.Diagnostic.Message, "combined") {
				t.Fatal(r.Status, r.Diagnostic)
			}
			if _, d := kernel.Verify(s, "use", nil); d == nil || !strings.Contains(d.Message, "combined") {
				t.Fatal(d)
			}
		} else if r.Status != "proved-in-subset" || r.Size != 4096 || r.Dependency.Indices[2047] != 0 || r.Dependency.Indices[2048] != 3 {
			t.Fatal(r.Status, r.Diagnostic)
		}
	}
}
