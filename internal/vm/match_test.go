package vm_test

import (
	"strings"
	"testing"

	bc "github.com/Zeruik/eidra-lang/internal/bytecode"
	"github.com/Zeruik/eidra-lang/internal/core"
)

func TestMatchControl(t *testing.T) {
	for _, tc := range []struct{ expr, want, out string }{
		{`match(read("7"),.ok(n)->n,.err(c)->1/0)`, "7", "7\n"},
		{`match(read("bad"),.err(c)->len(c),.ok(n)->1/0)`, "6", "bad\n"},
		{`match(read("2"),.ok(n)->match(read("3"),.err(c)->len(c),.ok(m)->n*m),.err(c)->0)`, "6", "2\n3\n"},
		{`match(read("0"),.ok(n)->[n,9],.err(c)->[len(c)])[0]`, "0", "0\n"},
		{`match(read("4"),.ok(n)->record(x:n),.err(c)->record(x:len(c))).x`, "4", "4\n"},
		{`match(read("1"),.ok(n)->n/0,.err(code)->0)`, "E2201", ""},
		{`match(read(""),.ok(n)->n,.err(c)->1/0)`, "E2201", ""},
		{`valueOr(read("3"),1/0)`, "E2201", ""},
	} {
		src := `edition 1; task read(raw:Text)->IntResult{show raw;return readInt(raw);}
 task main()->Int{return ` + tc.expr + `;}`
		p, im := program(t, src)
		r := compare(t, p, im, 2000)
		got := r.Value.String()
		if r.Err != nil {
			got = r.Err.Code
		}
		if got != tc.want || r.Output != tc.out {
			t.Fatalf("%s: %+v", tc.expr, r)
		}
		for i := 1; i <= r.Steps; i++ {
			compare(t, p, im, i)
		}
	}
}

func TestMatchLimits(t *testing.T) {
	one := `match(okInt(1),.ok(n)->n,.err(n)->len(n))`
	for _, n := range []int{128, 129} {
		src := "edition 1; fn main()->Int{return len([" + strings.Repeat(one+",", n-1) + one + "]);}"
		if n == 128 {
			p, im := program(t, src)
			if r := compare(t, p, im, 5000); r.Err != nil || r.Value.I != 128 {
				t.Fatal(r)
			}
		} else if _, d := core.Analyze(src); d == nil || d.Code != "E1204" {
			t.Fatal(d)
		}
	}
}

func TestMatchImage(t *testing.T) {
	src := `edition 1;fn main()->Int{return match(okInt(3),.ok(n)->n,.err(e)->0);}`
	_, im := program(t, src)
	code := im.ByName["main"].Code
	for i := 0; i < len(code); i += bc.Width {
		if code[i] == bc.BranchErr {
			code[i+1] ^= 1
			if _, _, d := bc.Decode(bc.Encode(src, im)); d == nil {
				t.Fatal("accepted altered decision target")
			}
			return
		}
	}
	t.Fatal("missing dispatch")
}
