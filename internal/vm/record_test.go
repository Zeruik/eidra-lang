package vm_test

import (
	"testing"

	bc "github.com/Zeruik/eidra-lang/internal/bytecode"
	"github.com/Zeruik/eidra-lang/internal/core"
)

func TestRecordLayout(t *testing.T) {
	src := `edition 1;
 fn main() -> Record(z: IntResult, a: Int, aa: Text)
 ensures retained: result.a == 9;
 {
 let rows: List<Record(aa:Text,z:IntResult,a:Int)> = [record(z:errInt("empty"), aa:"SKU", a:9)];
 return rows[0];
 }`
	formatted, d := core.Format(src)
	if d != nil {
		t.Fatal(d)
	}
	twice, d := core.Format(formatted)
	if d != nil || twice != formatted {
		t.Fatal("unstable format", d)
	}
	for _, s := range []string{src, formatted} {
		p, im := program(t, s)
		r := compare(t, p, im, 1000)
		if r.Err != nil || r.Value.String() != `{"a":9,"aa":"SKU","z":{"error":"empty"}}` {
			t.Fatal(r)
		}
		for n := 1; n < r.Steps; n++ {
			cut := compare(t, p, im, n)
			if cut.Err == nil || cut.Err.Code != "E2001" {
				t.Fatal(n, cut)
			}
		}
		// An image with an out-of-range projection must fail before execution.
		f := im.ByName["main"]
		found := false
		for at := 0; at < len(f.Code); at += bc.Width {
			if f.Code[at] != bc.Field {
				continue
			}
			f.Code[at+1] = 255
			raw := bc.Encode(s, im)
			found = true
			if _, _, err := bc.Decode(raw); err == nil || err.Code != "E3200" {
				t.Fatal("accepted changed slot")
			}
			break
		}
		if !found {
			t.Fatal("no field instruction")
		}
	}
}
