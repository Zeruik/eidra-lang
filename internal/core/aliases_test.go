package core

import (
	"fmt"
	"strings"
	"testing"
)

func TestAliasExpansion(t *testing.T) {
	for _, reverse := range []bool{true, false} {
		for _, n := range []int{16, 17} {
			var s strings.Builder
			s.WriteString("edition 1;module m {")
			for j := 0; j < n; j++ {
				i := j
				if reverse {
					i = n - 1 - j
				}
				rhs := fmt.Sprintf("A%d", i+1)
				if i == n-1 {
					rhs = "Int"
				}
				fmt.Fprintf(&s, "type A%d = %s;", i, rhs)
			}
			s.WriteString("fn value()->A0{return 3;}}")
			p, d := Analyze(s.String())
			if n == 16 {
				if d != nil || p.ByName["m.value"].Return != Int {
					t.Fatal(d)
				}
			} else if d == nil || d.Code != "E1214" {
				t.Fatal(d)
			}
		}
	}
	for _, tc := range []struct{ body, code string }{
		{"type A=A;", "E1213"},
		{"type A=B;type B=List<A>;", "E1213"},
		{"type A=List<Int>;type B=Record(x:A);", "E1313"},
		{"type A=List<Int>;type B=List<A>;", "E1107"},
		{"type A=IntResult;type B=List<A>;", "E1107"},
		{"type A=Bool;fn f(x:A in 0..1)->A{return x;}", "E1104"},
		{"type A=Record(a:Int,b:Int,c:Int,d:Int,e:Int,f:Int,g:Int,h:Int);type B=Record(a:A,b:A);", "E1322"},
		{"type Record=Int;", "E1210"},
		{"type A=Unknown;", "E1211"},
	} {
		if _, d := Analyze("edition 1;module m{" + tc.body + "}"); d == nil || d.Code != tc.code {
			t.Fatal(tc, d)
		}
	}
	src := "edition 1;module a{export type Same=Record(x:Int); fn type(export:Int)->Same{return record(x:export);}} module b{type Same=Record(x:Int); fn pass(x:a.Same)->Same{return x;}}"
	if _, d := Analyze(src); d != nil {
		t.Fatal(d)
	}
}
