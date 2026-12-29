package vm_test

import (
	"github.com/Zeruik/eidra-lang/internal/core"
	"testing"
)

func TestCheckedExits(t *testing.T) {
	for _, tc := range []struct {
		src        string
		want       int64
		show, code string
	}{
		{`fn main()->Int{var total=0; for v,i in [1,2,3,4] invariant count:i<=3;{
 if v==2{continue;}
 var n=0;
 while n<4 decreases 4-n;{
 set n=n+1;
 if n==1{continue;}
 if n==3{break;}
 set total=total+v;
 }
 if v==3{break;}
 }return total;}`, 4, "", ""},
		{`task cond()->Bool{show "head";return true;}
 task main()->Int{var n=0;while cond() invariant ok:n<=2; decreases 1-n;{
 for item in [0,2,3]{if item==0{continue;}set n=n+1;break;}
 if n==1 {continue;}else{break;}
 } return n;}`, 2, "head\nhead\n", ""},
		{`fn main()->Int{for v,i in [2] invariant final:i==0; {break;}return 0;}`, 0, "", "E2101"},
		{`task main()->Int{for v,i in [2] invariant final:i==0; {show "discard";continue;}return 0;}`, 0, "", "E2101"},
		{`fn main()->Int{var n=0;while true invariant ok:n==0;{set n=1;break;}return n;}`, 0, "", "E2101"},
		{`fn main()->Int{while true decreases 1;{continue;}return 0;}`, 0, "", "E2102"},
		{`fn main()->Int{for x in [1,2]{if x==1{continue;}else{return x;}}return 0;}`, 2, "", ""},
		{`fn break(continue:Int)->Int{return continue;}fn main()->Int{let break=3;return break(break);}`, 3, "", ""},
	} {
		src := "edition 1;" + tc.src
		formatted, d := core.Format(src)
		if d != nil {
			t.Fatal(d)
		}
		for _, s := range []string{src, formatted} {
			p, im := program(t, s)
			r := compare(t, p, im, core.MaxSteps)
			if tc.code != "" {
				if r.Err == nil || r.Err.Code != tc.code || r.Output != "" {
					t.Fatal(s, r)
				}
			} else if r.Err != nil || r.Value.I != tc.want || r.Output != tc.show {
				t.Fatal(s, r)
			}
			for n := 1; n < r.Steps; n++ {
				cut := compare(t, p, im, n)
				if cut.Err == nil || cut.Err.Code != "E2001" || cut.Output != "" {
					t.Fatal(n, cut)
				}
			}
		}
	}
}

func TestExitBoundaries(t *testing.T) {
	for _, tc := range []struct{ src, code string }{
		{"break;return 0;", "E1324"}, {"continue;return 0;", "E1324"},
		{"for x in [1]{break;return x;}return 0;", "E1302"},
		{"for x in [1]{if true{break;}else{continue;}let y=1;}return 0;", "E1302"},
		{"for x in [1]{break;}", "E1300"},
		{"for x in [1]{break;}return x;", "E1205"},
		{"while true{break;}continue;return 0;", "E1324"},
	} {
		_, d := core.Analyze("edition 1;fn main()->Int{" + tc.src + "}")
		if d == nil || d.Code != tc.code {
			t.Fatal(tc.src, d)
		}
	}
	p, im := program(t, "edition 1;fn main()->Int{while true{continue;}return 0;}")
	for _, n := range []int{core.MaxSteps, core.MaxSteps + 1} {
		r := compare(t, p, im, n)
		if r.Err == nil || n == core.MaxSteps && (r.Err.Code != "E2001" || r.Steps != n) || n > core.MaxSteps && r.Err.Code != "E2000" {
			t.Fatal(n, r)
		}
	}
}
