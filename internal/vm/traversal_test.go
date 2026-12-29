package vm_test

import (
	"fmt"
	"github.com/Zeruik/eidra-lang/internal/core"
	"strings"
	"testing"
)

func TestTraversalDifferential(t *testing.T) {
	for _, tc := range []struct{ src, want, output, code string }{
		{`task source()->List<Int>{show "read";return [2,3];}
 task main()->Int{var n=0; for a,i in source() {for b,j in [4,5] {set n=n+a*b+i+j;}} return n;}`, "49", "read\n", ""},
		{`fn main()->Int{var rows=[2,4,6]; var n=0; for row in rows {set rows=[9]; set n=n+row;}return n;}`, "12", "", ""},
		{`fn main()->Int ensures first:result==8; {for a,i in [8,0] invariant once:i==0; {return 8/a*8;}return 0;}`, "8", "", ""},
		{`fn main()->Int ensures wrong:result==0; {for a in [7]{return a;}return 0;}`, "", "", "E2101"},
		{`fn main()->Int{for a,i in [1] invariant last:i<1;{}return 9;}`, "", "", "E2101"},
		{`fn id(i:Int,v:Int)->Int{return v;} fn no(i:Int,v:Int)->Bool{return false;}
 fn main()->Int{for x,i in collect(->id,[1],->no) invariant initial:i>0;{return x;}return 2;}`, "", "", "E2101"},
		{`fn for(for:Int)->Int{return for;} fn main()->Int{let for=3;return for(for);}`, "3", "", ""},
		{`fn main()->Int{var n=0;for x in [1,2] {set n=n+x;} for x in [true,false] {if x {set n=n+1;}}return n;}`, "4", "", ""},
	} {
		src := "edition 1;" + tc.src
		formatted, d := core.Format(src)
		if d != nil {
			t.Fatal(d)
		}
		for _, s := range []string{src, formatted} {
			p, im := program(t, s)
			r := compare(t, p, im, 5000)
			if tc.code != "" {
				if r.Err == nil || r.Err.Code != tc.code {
					t.Fatal(s, r)
				}
				continue
			}
			if r.Err != nil || r.Output != tc.output || r.Value.String() != tc.want {
				t.Fatal(s, r)
			}
			for fuel := 1; fuel < r.Steps; fuel++ {
				cut := compare(t, p, im, fuel)
				if cut.Err == nil || cut.Err.Code != "E2001" {
					t.Fatal(fuel, cut)
				}
			}
		}
	}
}
func TestTraversalScope(t *testing.T) {
	for _, tc := range []struct{ body, code string }{
		{"for x in [1] {return x;}", "E1300"},
		{"for x in 9 {} return 0;", "E1323"},
		{"for x in \"abc\" {} return 0;", "E1323"},
		{"for x,i in [1] {set i=2;}return 0;", "E1303"},
		{"for x in [1] {set x=1;}return 0;", "E1303"},
		{"for x,x in [1] {}return 0;", "E1203"},
		{"let x=1;for x in [1]{}return 0;", "E1203"},
		{"for x,i in [1] invariant bad:x==1;{}return 0;", "E1205"},
		{"for x,i in [1]{}return i;", "E1205"},
		{"for x in [1]{}return x;", "E1205"},
		{"for x in source(){}return 0;", "E1401"},
		{"for x in [1]{show text(x);}return 0;", "E1400"},
	} {
		_, d := core.Analyze("edition 1; task source()->List<Int>{return [1];} fn main()->Int{" + tc.body + "}")
		if d == nil || d.Code != tc.code {
			t.Fatal(tc.body, d)
		}
	}
}

func TestTraversalSlots(t *testing.T) {
	for _, n := range []int{core.MaxSlots - 3, core.MaxSlots - 2} {
		var src strings.Builder
		src.WriteString("edition 1; fn main()->Int{")
		for i := 0; i < n; i++ {
			fmt.Fprintf(&src, "let x%d=1;", i)
		}
		src.WriteString("for item in [9] {return item;} return 0;}")
		if n == core.MaxSlots-3 {
			p, im := program(t, src.String())
			if r := compare(t, p, im, 10000); r.Err != nil || r.Value.I != 9 {
				t.Fatal(r)
			}
		} else if _, d := core.Analyze(src.String()); d == nil || d.Code != "E1204" {
			t.Fatal(d)
		}
	}
}
