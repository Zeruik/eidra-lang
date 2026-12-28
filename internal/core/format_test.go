package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFormatting(t *testing.T) {
	inputs := []string{
		`edition 1; // keep
fn x(a:Int in -1..2)->List<Int>{let b=[-a,-1];return push(b,- -a);}`,
		`edition 1;fn main()->Bool{if (1<2)&&true{return !(1>2);}else{return false;}}`,
		"edition 1;\n// before\nfn main() -> Int { return 2 - -1; // after\n}\n",
	}
	paths, _ := filepath.Glob("../../examples/*.eidra")
	for _, path := range paths {
		b, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		inputs = append(inputs, string(b))
	}
	for _, src := range inputs {
		out, d := Format(src)
		if d != nil {
			t.Fatal(d, src)
		}
		again, d := Format(out)
		if d != nil || again != out {
			t.Fatalf("non-idempotent %v\n%s\n%s", d, out, again)
		}
		if strings.Count(src, "//") != strings.Count(out, "//") {
			t.Fatal("lost comment")
		}
		if _, d := Analyze(out); d != nil {
			t.Fatal(d, out)
		}
	}
}
