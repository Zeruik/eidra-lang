package vm_test

import (
	"testing"

	"github.com/Zeruik/eidra-lang/internal/core"
)

func TestLabelledCalls(t *testing.T) {
	const f = "edition 1;fn f(a:Int in 1..7,b:Int)->Int requires positive:b>0;{return a*10+b;}task once(n:Int)->Int{show text(n);return n;}"
	for _, c := range []struct{ body, want, out, code string }{
		{"task main()->IntResult{return admit(->f,a=once(n=0),b=once(n=8));}", "error(domain_1)", "0\n8\n", ""},
		{"task main()->Int{return f(a=once(n=5),b=once(n=2));}", "52", "5\n2\n", ""},
		{"fn main()->IntResult{return admit(->f,a=1,b=0);}", "", "", "E2101"},
		{"fn main()->IntResult{return admit(->f,a=0,b=1/0);}", "", "", "E2201"},
		{"fn main()->Int{return f(a=0,b=2);}", "", "", "E2100"},
		{"fn readInt(n:Int)->Int{return n;}fn main()->Int{return readInt(n=f(a=2,b=3));}", "23", "", ""},
	} {
		src := f + c.body
		formatted, d := core.Format(src)
		if d != nil {
			t.Fatal(d)
		}
		for _, s := range []string{src, formatted} {
			p, im := program(t, s)
			r := compare(t, p, im, core.MaxSteps)
			if c.code != "" {
				if r.Err == nil || r.Err.Code != c.code {
					t.Fatal(s, r.Err)
				}
			} else if r.Err != nil || r.Output != c.out || r.Value.String() != c.want {
				t.Fatal(s, r)
			}
		}
	}
}

func TestLabelErrors(t *testing.T) {
	for call, code := range map[string]string{
		"f(b=2,a=1)": "E1332", "f(a=1,a=2)": "E1332", "f(a=1,2)": "E1331", "f(1,b=2)": "E1331",
		"f(a=1)": "E1308", "f(a=true,b=1)": "E1301", "len(s=\"x\")": "E1333", "readInt(s=\"1\")": "E1333",
		"admit(->f,a=1,x=2)": "E1332", "admit(->f,a=1,2)": "E1331", "job(n=1)": "E1401",
	} {
		_, d := core.Analyze("edition 1;fn f(a:Int in 1..7,b:Int)->Int{return a+b;}task job(n:Int)->Int{return n;}fn main()->Int{return " + call + ";}")
		if d == nil || d.Code != code {
			t.Errorf("%s: want %s got %v", call, code, d)
		}
	}
}
