package vm_test

import (
	"github.com/Zeruik/eidra-lang/internal/core"
	"github.com/Zeruik/eidra-lang/internal/prove"
	"strings"
	"testing"
)

func TestTypedOutcomes(t *testing.T) {
	for _, tc := range []struct{ src, want, output, code string }{
		{`fn main()->Result<Bool>{succeed false;}`, `{"ok":false}`, "", ""},
		{`fn main()->Result<Text>{succeed "";}`, `{"ok":""}`, "", ""},
		{`fn main()->Result<Int>{try n=okInt(2);succeed n;}`, "ok(2)", "", ""},
		{`fn main()->IntResult{try n=readInt("x");succeed n;}`, "error(syntax)", "", ""},
		{`fn main()->Result<Text>{fail "upper_CASE";}`, "", "", "E2211"},
		{`fn main()->Result<Text> ensures bad: isOk(result); {try x=readInt("x");succeed text(x);}`, "", "", "E2101"},
		{`task bad()->Result<Bool>{show "once";fail "reason";}
 task main()->Result<Record(id:Int)>{for i in [1,2]{try ok=bad();show "unreachable";}succeed record(id:3);}`, `{"error":"reason"}`, "once\n", ""},
		{`task get()->Result<Text>{show "read";succeed "valid";}
 task main()->Result<Bool>{try x=get();succeed x=="valid";}`, `{"ok":true}`, "read\n", ""},
		{`fn get()->Result<Record(n:Int)>{succeed record(n:7);}
 fn main()->Int{return match(get(),.err(e)->1/0,.ok(row)->row.n);}`, "7", "", ""},
		{`fn get()->Result<Text>{succeed "x";}
 fn main()->Text{return valueOr(get(),"y")+errorCode(get());}`, "x", "", ""},
		{`fn get()->Result<Text>{fail "absent";}
 fn main()->Text{return valueOr(get(),"y")+errorCode(get());}`, "yabsent", "", ""},
		{`module x{type Result=Text;fn try(fail:Result)->Text{return fail;}} fn main()->Text{let succeed="old";return x.try(succeed);}`, "old", "", ""},
	} {
		src := "edition 1;" + tc.src
		formatted, d := core.Format(src)
		if d != nil {
			t.Fatal(d)
		}
		for _, s := range []string{src, formatted} {
			p, im := program(t, s)
			r := compare(t, p, im, 10000)
			if tc.code != "" {
				if r.Err == nil || r.Err.Code != tc.code || r.Output != "" {
					t.Fatal(s, r)
				}
			} else if r.Err != nil || r.Value.String() != tc.want || r.Output != tc.output {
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
func TestOutcomeRejections(t *testing.T) {
	for _, tc := range []struct{ body, code string }{
		{"Int{try x=readInt(\"1\");return x;}", "E1326"},
		{"Result<Text>{try x=1;succeed x;}", "E1327"},
		{"Result<Bool>{succeed 0;}", "E1301"},
		{"Result<Text>{fail 3;}", "E1301"},
		{"Result<Text>{try x=readInt(\"1\");set x=0;succeed text(x);}", "E1303"},
		{"Result<Text>{try x=effect();succeed x;}", "E1401"},
		{"Result<Text>{if true{try x=readInt(\"1\");}succeed text(x);}", "E1205"},
		{"Result<Result<Text>>{fail \"x\";}", "E1325"},
		{"Result<List<List<Int>>>{fail \"x\";}", "E1107"},
		{"Result<IntResult>{fail \"x\";}", "E1325"},
		{"Result<Text>{fail \"x\";succeed \"bad\";}", "E1302"},
		{"Result<Text>{succeed valueOr(raw(),false);}", "E1301"},
	} {
		_, d := core.Analyze(`edition 1;task effect()->Result<Text>{succeed "x";}fn raw()->Result<Text>{fail "x";}fn main()->` + tc.body)
		if d == nil || d.Code != tc.code {
			t.Fatal(tc.body, d)
		}
	}
}
func TestOutcomeLimits(t *testing.T) {
	p, im := program(t, `edition 1;fn main()->Result<Text>{succeed "`+strings.Repeat("a", core.MaxOutput)+`";}`)
	if r := compare(t, p, im, core.MaxSteps); r.Err == nil || r.Err.Code != "E2004" {
		t.Fatal("encoded wrapper must count")
	}
	p, im = program(t, `edition 1;fn item()->Result<Bool>{succeed true;}fn main()->Int{var n=0;while n<60000{let v=item();set n=n+1;}return n;}`)
	if r := compare(t, p, im, core.MaxSteps); r.Err == nil || r.Err.Code != "E2002" {
		t.Fatal(r)
	}
	p, _ = program(t, `edition 1;fn main()->Result<Int> ensures valid:isOk(result);{try x=okInt(1);succeed x;}`)
	if r := prove.Verify(p, "main"); r.Status != "proof_unknown" {
		t.Fatal(r)
	}
}

func TestOutcomeConsumerIsUnknown(t *testing.T) {
	p, _ := program(t, `edition 1; fn policy(a:Bool)->Result<Bool> ensures explicit:isOk(result)==a;{if a{succeed false;}fail "absent";} fn consumer(a:Bool)->Bool ensures valid:result==false;{return match(policy(a),.ok(x)->x,.err(c)->false);}fn main()->Bool{return consumer(true);}`)
	for _, target := range []string{"consumer", "policy"} {
		if r := prove.Verify(p, target); r.Status != "proof_unknown" {
			t.Fatal(r)
		}
	}
}
