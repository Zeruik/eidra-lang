package vm_test

import (
	"strings"
	"testing"

	"github.com/Zeruik/eidra-lang/internal/core"
	"github.com/Zeruik/eidra-lang/internal/prove"
)

func TestTableLimits(t *testing.T) {
	half := strings.Repeat(",", 2047)
	rows := half + `\r\n` + half
	for _, c := range []struct{ s, want string }{
		{"", `ok(0)`}, {rows, `ok(4096)`}, {rows + ",", `error(csv_cells)`},
		{rows + `,a\"`, `error(csv_quote)`}, {rows + `\n`, `ok(4096)`},
	} {
		p, im := program(t, `edition 1;fn main()->Result<Int>{try cells=csvTable("`+c.s+`");succeed len(cells);}`)
		r := compare(t, p, im, core.MaxSteps)
		if r.Err != nil || r.Value.String() != c.want {
			t.Fatal(c.want, r.Err, r.Value.String())
		}
	}
	p, im := program(t, `edition 1;fn main()->Bool ensures valid:result;{return isOk(csvTable("a,b\n,c"));}`)
	if r := prove.Verify(p, "main"); r.Status != "proof_unknown" {
		t.Fatal(r)
	}
	r := compare(t, p, im, core.MaxSteps)
	if r.Err != nil {
		t.Fatal(r.Err)
	}
	for i := 1; i < r.Steps; i++ {
		if x := compare(t, p, im, i); x.Err == nil || x.Err.Code != "E2001" {
			t.Fatal(i, x)
		}
	}
	p, im = program(t, `edition 1;fn main()->Bool{let s="`+rows+`";`+strings.Repeat(`if !isOk(csvTable(s)){return false;}`, 5)+`return true;}`)
	if r := compare(t, p, im, core.MaxSteps); r.Err == nil || r.Err.Code != "E2002" {
		t.Fatal(r)
	}
}
