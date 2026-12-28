package vm_test

import (
	"crypto/sha256"
	"fmt"
	"math/rand"
	"os"
	"reflect"
	"testing"

	bc "github.com/Zeruik/eidra-lang/internal/bytecode"
	"github.com/Zeruik/eidra-lang/internal/core"
	"github.com/Zeruik/eidra-lang/internal/ref"
	"github.com/Zeruik/eidra-lang/internal/value"
	"github.com/Zeruik/eidra-lang/internal/vm"
)

func program(t *testing.T, s string) (*core.Program, *bc.Image) {
	t.Helper()
	p, d := core.Analyze(s)
	if d != nil {
		t.Fatal(s, d)
	}
	im := bc.Compile(p)
	src := bc.Encode(s, im)
	q, decoded, d := bc.Decode(src)
	if d != nil || !reflect.DeepEqual(im, decoded) || q.Source != s {
		t.Fatalf("bad image roundtrip %v", d)
	}
	return p, decoded
}
func compare(t *testing.T, p *core.Program, im *bc.Image, fuel int) value.Result {
	t.Helper()
	a, b := ref.Run(p, "main", nil, fuel), vm.Run(im, "main", nil, fuel)
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("fuel %d\n%s\nreference %+v\nVM %+v", fuel, p.Source, a, b)
	}
	return a
}
func TestExamples(t *testing.T) {
	for name, want := range map[string]string{"hello": "你好，Eidra!", "signal": "21", "series": "[1, 15, 55]", "fail/ceiling": "E2101", "fail/loop": "E2001"} {
		data, err := os.ReadFile("../../examples/" + name + ".eidra")
		if err != nil {
			t.Fatal(err)
		}
		p, im := program(t, string(data))
		r := compare(t, p, im, 800)
		got := r.Value.String()
		if r.Err != nil {
			got = r.Err.Code
		}
		if got != want {
			t.Errorf("%s: %s", name, got)
		}
		// Every possible interruption point must identify the same source span.
		for n := 1; n <= r.Steps; n++ {
			compare(t, p, im, n)
		}
	}
}
func TestTrapsAndControl(t *testing.T) {
	tests := []struct{ s, want string }{
		{"fn main() -> Int {return 9223372036854775807 + 1;}", "E2200"},
		{"fn main() -> Int {return -9223372036854775808 - 1;}", "E2200"},
		{"fn main() -> Int {return -9223372036854775808 / -1;}", "E2200"},
		{"fn main() -> Int {return -9223372036854775808 % -1;}", "0"},
		{"fn main() -> Int {return -1 * -9223372036854775808;}", "E2200"},
		{"fn main() -> Int {return -9223372036854775808 * -1;}", "E2200"},
		{"fn main() -> Int {return -(-9223372036854775808);}", "E2200"},
		{"fn main() -> Int {return -17 % 5;}", "-2"},
		{"fn main() -> Int {return -17 / 5;}", "-3"},
		{"fn main() -> Int {return 1 % 0;}", "E2201"},
		{"fn main() -> Int {return [7][-1];}", "E2202"},
		{`fn main() -> Text {return "😺"[1];}`, "E2202"},
		{`fn main() -> Text {return "😺π"[0];}`, "😺"},
		{"fn main() -> Bool {return false && 1 / 0 > 0 || true || 1 / 0 > 0;}", "true"},
		{"fn main() -> Int {return main();}", "E2003"},
		{"fn f(x: Int in 1..2)->Int{return x;} fn main()->Int{return f(0);}", "E2100"},
		{"fn main()->Int requires nope: false; {return 1;}", "E2101"},
		{"fn main()->Int {while false invariant inv: false; {} return 2;}", "E2101"},
		{"fn main()->Int {while true decreases 1; {} return 2;}", "E2102"},
		{"fn main()->Int {while true decreases -1; {} return 2;}", "E2102"},
		{"fn main()->Int ensures post: result==4; {while true {if true {return 3;}}return 4;}", "E2101"},
		{"fn main()->Int {var i=2; while i>0 decreases i; {var j=2; while j>0 decreases j;{set j=j-1;} set i=i-1;} return i;}", "0"},
		{`task main()->Text {show "hidden"; assert fail: false; return "x";}`, "E2101"},
		{`fn main()->Text {var s="x";while true {set s=s+s;}return s;}`, "E2005"},
		{"fn main()->Int {var a=[1];while true {set a=push(a,1);}return len(a);}", "E2002"},
	}
	for _, tc := range tests {
		p, im := program(t, "edition 1; "+tc.s)
		r := compare(t, p, im, 10000)
		got := r.Value.String()
		if r.Err != nil {
			got = r.Err.Code
			if r.Output != "" {
				t.Error("effect leak")
			}
		}
		if got != tc.want {
			t.Errorf("%s got %s, want %s", tc.s, got, tc.want)
		}
	}
}
func TestGenerated(t *testing.T) {
	rng := rand.New(rand.NewSource(210))
	var expr func(int) string
	expr = func(n int) string {
		if n <= 0 {
			return fmt.Sprint(rng.Intn(51) - 25)
		}
		return "(" + expr(n-1) + string("+-*/%"[rng.Intn(5)]) + expr(n-1) + ")"
	}
	for i := 0; i < 500; i++ {
		p, im := program(t, "edition 1;fn main()->Int{return "+expr(1+rng.Intn(5))+";}")
		compare(t, p, im, 1000)
	}
}
func TestRejectModifiedImage(t *testing.T) {
	p, im := program(t, "edition 1;fn main()->Int{return 1;}")
	img := bc.Encode(p.Source, im)
	for i := 0; i < len(img); i++ {
		if _, _, d := bc.Decode(img[:i]); d == nil {
			t.Fatalf("accepted prefix %d", i)
		}
	}
	for i := 0; i < len(img)-32; i++ {
		v := append([]byte(nil), img...)
		v[i] ^= 0xff
		h := sha256.Sum256(v[:len(v)-32])
		copy(v[len(v)-32:], h[:])
		if _, _, d := bc.Decode(v); d == nil {
			t.Fatalf("accepted altered byte %d", i)
		}
	}
}
func FuzzImage(f *testing.F) {
	src := "edition 1;fn main()->Int{return 1;}"
	p, _ := core.Analyze(src)
	f.Add(bc.Encode(src, bc.Compile(p)))
	f.Fuzz(func(t *testing.T, b []byte) {
		p, im, d := bc.Decode(b)
		if d == nil {
			if !reflect.DeepEqual(b, bc.Encode(p.Source, im)) {
				t.Fatal("accepted noncanonical image")
			}
		}
	})
}
