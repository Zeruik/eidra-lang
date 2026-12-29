package review

import (
	"os"
	"strings"
	"testing"

	"github.com/Zeruik/eidra-lang/internal/core"
	"github.com/Zeruik/eidra-lang/internal/prove"
)

func checked(t *testing.T, s string) *core.Program {
	t.Helper()
	p, d := core.Analyze(s)
	if d != nil {
		t.Fatal(d)
	}
	return p
}
func file(t *testing.T, name string) *core.Program {
	b, e := os.ReadFile("../../examples/" + name + ".eidra")
	if e != nil {
		t.Fatal(e)
	}
	return checked(t, string(b))
}
func TestUnderspecification(t *testing.T) {
	a, b := file(t, "review/baseline"), file(t, "review/mutant")
	changes := Diff(a, b)
	if len(changes) != 1 || changes[0].Review || changes[0].Key != "normalize/body" {
		t.Fatal(changes)
	}
	diff, d := Compare(a, b, "normalize")
	if d != nil || diff.Inputs["raw"] != int64(9) || diff.Before != "8" || diff.After != "7" {
		t.Fatal(d, diff)
	}
	strong := file(t, "signal")
	wrong := checked(t, strings.Replace(strong.Source, "return 8;", "return 7;", 1))
	if r := prove.Verify(wrong, "normalize"); r.Status != "counterexample" || r.Diagnostic.Obligation != "normalize#above" {
		t.Fatal(r)
	}
	if _, d := Compare(strong, wrong, "normalize"); d == nil {
		t.Fatal("cannot compare an unverified row")
	}
}
func TestProtectedEdits(t *testing.T) {
	old := file(t, "signal")
	for _, edit := range [][2]string{
		{"result <= 8", "true"}, {"raw != -3", "raw > 3"}, {"-4..12", "-2..10"},
		{"assert mid: normalize(5) == 5;", ""}, {"decreases len(samples) - i;", ""},
		{"invariant cursor: i >= 0 && i <= len(samples);", ""},
		{"assert high: normalize(12) == 8;", "if false {assert high: normalize(12) == 8;}"},
	} {
		candidate := checked(t, strings.Replace(old.Source, edit[0], edit[1], 1))
		flagged := false
		for _, change := range Diff(old, candidate) {
			flagged = flagged || change.Review
		}
		if !flagged {
			t.Errorf("missed %q", edit)
		}
	}
	whitespace := checked(t, "// a comment\n"+strings.ReplaceAll(old.Source, "return ", "return  "))
	if changes := Diff(old, whitespace); len(changes) != 0 {
		t.Fatal(changes)
	}
	if diff, d := Compare(old, whitespace, "normalize"); d != nil || diff.Checked != 17 || diff.Before != "" {
		t.Fatal(diff, d)
	}
}
func TestBodyClause(t *testing.T) {
	for _, c := range []string{"requires body: true; {return 1;}", "ensures body: true; {return 1;}", "{assert body: true;return 1;}", "{while false invariant body: true; {}return 1;}"} {
		s := "edition 1; fn f()->Int " + c
		edits := Diff(checked(t, s), checked(t, strings.Replace(s, "body: true", "body: false", 1)))
		found := false
		for _, item := range edits {
			if item.Key != "f/body" && item.Review {
				found = true
			}
		}
		if !found {
			t.Fatal(edits)
		}
	}
}

func TestAliasSurface(t *testing.T) {
	parse := func(decl string) *core.Program {
		return checked(t, "edition 1; module m { type Inner = Int; "+decl+" } fn main() -> Int { return 0; }")
	}
	base := parse("export type Width = Inner;")
	if d := Diff(base, parse("export type Width = Int;")); len(d) != 0 {
		t.Fatal(d)
	}
	for _, decl := range []string{"type Width = Int;", "export type Width = Bool;"} {
		if d := Diff(base, parse(decl)); len(d) != 1 || d[0].Key != "m.Width/type" || !d[0].Review {
			t.Fatal(d)
		}
	}
}

func TestTraversalChangesContractContext(t *testing.T) {
	parse := func(items string) *core.Program {
		return checked(t, "edition 1; fn main()->Int{for x,i in "+items+" invariant bounded:i<=1;{assert ok:x>0;} return 0;}")
	}
	changes := Diff(parse("[1]"), parse("[1,2]"))
	flagged := 0
	for _, d := range changes {
		if d.Review {
			flagged++
		}
	}
	if flagged != 2 {
		t.Fatal(changes)
	}
}

func TestReviewLoopTransfers(t *testing.T) {
	parse := func(condition, op string) *core.Program {
		return checked(t, "edition 1;fn main()->Int{for x in [1,2]{if "+condition+"{"+op+";}}return 0;}")
	}
	start := parse("x==1", "break")
	for _, next := range []*core.Program{parse("x==1", "continue"), parse("x==2", "break")} {
		found := false
		for _, c := range Diff(start, next) {
			if strings.Contains(c.Key, "/transfer/") && c.Review {
				found = true
			}
		}
		if !found {
			t.Fatal("missed a change to guarded loop control")
		}
	}
}

func TestReviewMapperIdentity(t *testing.T) {
	parse := func(name string) *core.Program {
		return checked(t, "edition 1;fn a(i:Int,x:Int)->IntResult{return okInt(i);} fn b(i:Int,x:Int)->IntResult{return okInt(x);} fn main()->Result<List<Int>>{return gather(->"+name+",[5]);}")
	}
	if changes := Diff(parse("a"), parse("b")); len(changes) != 1 || changes[0].Key != "main/body" {
		t.Fatal(changes)
	}
}
