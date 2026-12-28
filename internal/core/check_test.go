package core

import (
	"strings"
	"testing"
)

func TestTypedProgram(t *testing.T) {
	p, d := Analyze("edition 1; module unit { fn double(x: Int in -4..4) -> Int ensures twice: result == x * 2; {return x + x;} } fn main() -> Int {let x = [1,2]; return unit.double(x[0]);}")
	if d != nil {
		t.Fatal(d)
	}
	f := p.ByName["main"]
	if len(f.Slots) != 1 || f.Slots[0] != List(Int) || f.Body[1].Value.Type != Int || len(p.Refs) != 9 || p.Refs[8].Decl != p.ByName["unit.double"].NameLoc {
		t.Fatalf("bad type or refs %v %v", f, p.Refs)
	}
}
func TestMalformed(t *testing.T) {
	cases := []struct{ input, code string }{
		{"edition 0;", "E1102"},
		{"edition 1;\xff", "E1001"},
		{"edition 1; fn f() -> Text { return \"\\x41\"; }", "E1005"},
		{"edition 1; fn f() -> Int {return 9223372036854775808;}", "E1106"},
		{"edition 1; fn f() -> Int {return true;}", "E1301"},
		{"edition 1; fn f() -> Int {return result;}", "E1205"},
		{"edition 1; fn f() -> Int {let x=0; set x=1;return x;}", "E1303"},
		{"edition 1; fn f() -> Int {if true {return 1;}}", "E1300"},
		{"edition 1; test a {assert x: true; assert x: true;}", "E1206"},
		{"edition 1; task f() -> Bool {return true;} task g() -> Bool requires id: f(); {return f();}", "E1401"},
		{"edition 1; fn f() -> Bool {show \"no\";return false;}", "E1400"},
		{"edition 1; fn f(x: Int in 8..1) -> Int {return x;}", "E1104"},
		{"edition 1; fn f() -> Int {return " + strings.Repeat("1+", 200) + "1;}", "E1101"},
		{"edition 1; fn f() -> Int {return " + strings.Repeat("(", 200) + "1;}", "E1101"},
		{"edition 1; fn f() -> Int {return 3}", "E1100"},
	}
	for _, tc := range cases {
		if _, d := Analyze(tc.input); d == nil || d.Code != tc.code || d.Start == nil {
			t.Errorf("%q got %v want %s", tc.input, d, tc.code)
		}
	}
}
func FuzzAnalyze(f *testing.F) {
	f.Add("edition 1; fn main() -> Bool {return true;}")
	f.Add("edition 1; test a {let x=[1,2];assert a: x[0]==1;}")
	f.Fuzz(func(t *testing.T, s string) {
		if len(s) > MaxSource {
			return
		}
		p, d := Analyze(s)
		if d == nil && p == nil {
			t.Fatal("empty success")
		}
		if d != nil && (d.Span.Start < 0 || d.Span.End > len(s) || d.Span.End < d.Span.Start) {
			t.Fatal(d)
		}
	})
}
