package vm_test

import (
	"github.com/Zeruik/eidra-lang/internal/core"
	"github.com/Zeruik/eidra-lang/internal/prove"
	"strings"
	"testing"
)

func TestCSV(t *testing.T) {
	for expr, want := range map[string]string{
		`csvRows("")`:        `{"ok":[]}`,
		`csvFields("")`:      `{"ok":[""]}`,
		`csvRows("\n\r\n")`:  `{"ok":["",""]}`,
		`csvFields("a\n")`:   `{"error":"csv_separator"}`,
		`csvRows("a\r")`:     `{"error":"csv_cr"}`,
		`csvRows("a\"")`:     `{"error":"csv_quote"}`,
		`csvRows("\"a\" ")`:  `{"error":"csv_tail"}`,
		`csvRows("\"a\"\"")`: `{"error":"csv_unclosed"}`,
		`csvFields("` + "\uFEFF" + `a,\"😀,\r\n\"\"\",")`: `{"ok":["` + "\uFEFF" + `a","😀,\r\n\"",""]}`,
	} {
		p, im := program(t, `edition 1;fn main()->Result<List<Text>>{return `+expr+`;}`)
		r := compare(t, p, im, core.MaxSteps)
		if r.Err != nil || r.Value.String() != want {
			t.Fatal(expr, r.Err, r.Value.String())
		}
		for i := 1; i < r.Steps; i++ {
			if cut := compare(t, p, im, i); cut.Err == nil || cut.Err.Code != "E2001" {
				t.Fatal(i, cut)
			}
		}
	}
	p, im := program(t, `edition 1;fn csvRows(x:Int)->Int{return x;} fn main()->Int{return csvRows(3);}`)
	if r := compare(t, p, im, 100); r.Err != nil || r.Value.String() != "3" {
		t.Fatal(r)
	}
	p, _ = program(t, `edition 1;fn main()->Bool ensures valid:result;{return isOk(csvRows("a"));}`)
	if r := prove.Verify(p, "main"); r.Status != "proof_unknown" {
		t.Fatal(r)
	}
}

func TestCSVLimits(t *testing.T) {
	rows := strings.Repeat(`\n`, core.MaxItems)
	fields := strings.Repeat(",", core.MaxItems-1)
	for _, c := range []struct{ op, s, err string }{
		{"csvRows", rows, ""}, {"csvRows", rows + "a", "csv_rows"},
		{"csvFields", fields, ""}, {"csvFields", fields + ",", "csv_fields"},
	} {
		p, im := program(t, `edition 1;fn main()->Result<List<Text>>{return `+c.op+`("`+c.s+`");}`)
		r := compare(t, p, im, core.MaxSteps)
		if r.Err != nil {
			t.Fatal(r.Err)
		}
		if c.err == "" {
			if len(r.Value.Payload().L) != core.MaxItems {
				t.Fatal(c.op)
			}
		} else if r.Value.String() != `{"error":"`+c.err+`"}` {
			t.Fatal(c.op, r.Value.String())
		}
	}
	for n := core.MaxText - 2; n <= core.MaxText-1; n++ {
		p, im := program(t, `edition 1;fn main()->Bool{return isOk(csvLine(["`+strings.Repeat("a", n)+`"]));}`)
		r := compare(t, p, im, core.MaxSteps)
		if r.Err != nil || (r.Value.String() == "true") != (n == core.MaxText-2) {
			t.Fatal(n, r)
		}
	}
	p, im := program(t, `edition 1;fn main()->Bool{let data="`+rows+`";`+strings.Repeat(`if !isOk(csvRows(data)){return false;}`, 24)+`return true;}`)
	if r := compare(t, p, im, core.MaxSteps); r.Err == nil || r.Err.Code != "E2002" {
		t.Fatal(r)
	}
}
