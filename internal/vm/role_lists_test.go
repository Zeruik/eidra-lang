package vm_test

import (
	"strings"
	"testing"

	"github.com/Zeruik/eidra-lang/internal/core"
	"github.com/Zeruik/eidra-lang/internal/ir"
	"github.com/Zeruik/eidra-lang/internal/prove"
)

const bins = stockRoles + `
 export type Bin=List<Alias>;
 export type Locked=List<Hold>;
 fn map(i:Int,x:Int)->Count{return make(x);}
 fn parse(i:Int,x:Int)->Result<Count> requires allowed:x!=7;{if x<0{fail "bad";}succeed make(x);}
 fn keep(i:Int,x:Count)->Bool{return read(x)>0;}
 fn other(i:Int,x:Hold)->Bool{return true;}
 fn first(xs:Bin)->Int{return read(xs[0]);}
 fn bounded(n:Int in 0..9)->Bin{return [make(n)];}
 }`

func TestRoleLists(t *testing.T) {
	for _, tc := range []struct{ body, want, trap string }{
		{"let xs:stock.Bin=[stock.make(3)];let ys=push(xs,stock.make(5));return stock.read(ys[1])+len(xs);", "6", ""},
		{"let xs=collect(->stock.map,[0,5,0],->stock.keep);return stock.first(xs);", "5", ""},
		{"let xs=collect(->stock.map,[0],->stock.keep);return len(xs);", "0", ""},
		{"return stock.first(valueOr(admit(->stock.bounded,11),[stock.make(3)]));", "3", ""},
		{"let batch=gather(->stock.parse,[-1,7]);return match(batch,.ok(xs)->len(xs),.err(e)->-1);", "-1", ""},
		{"return len(valueOr(gather(->stock.parse,[7,-1]),[stock.make(4)]));", "", "E2101"},
		{"let xs=valueOr(gather(->stock.parse,[1,3]),[stock.make(0)]);var sum=0;for x in xs{set sum=sum+stock.read(x);}return sum;", "4", ""},
	} {
		s := bins + "fn main()->Int{" + tc.body + "}"
		formatted, d := core.Format(s)
		if d != nil {
			t.Fatal(d)
		}
		for _, src := range []string{s, formatted} {
			p, im := program(t, src)
			r := compare(t, p, im, core.MaxSteps)
			if tc.trap != "" {
				if r.Err == nil || r.Err.Code != tc.trap {
					t.Fatal(r)
				}
				continue
			}
			if r.Err != nil || r.Value.String() != tc.want {
				t.Fatal(tc, r)
			}
			for i := 1; i < r.Steps; i++ {
				cut := compare(t, p, im, i)
				if cut.Err == nil || cut.Err.Code != "E2001" {
					t.Fatal(i, cut)
				}
			}
			if prove.Verify(p, "main").Status != "proof_unknown" {
				t.Fatal("unexpected proof")
			}
		}
	}
}

func TestRoleListBoundary(t *testing.T) {
	for body, code := range map[string]string{
		"fn main()->stock.Bin{return [stock.make(0)];}":                                   "E1335",
		"fn main()->Result<stock.Bin>{fail \"empty\";}":                                   "E1335",
		"fn f(x:List<stock.Hold>)->Int{return len(x);}":                                   "E1212",
		"fn f(x:stock.Locked)->Int{return x[0];}":                                         "E1301",
		"fn f(x:stock.Bin)->Int{return unwrap(->stock.Alias,x[0]);}":                      "E1334",
		"fn f(x:stock.Bin)->Text{return text(x[0]);}":                                     "E1310",
		"fn f(x:stock.Bin)->Bool{return x[0]==x[0];}":                                     "E1307",
		"fn f(x:stock.Bin)->List<Int>{return x;}":                                         "E1301",
		"fn f(x:stock.Bin)->stock.Bin{return push(x,0);}":                                 "E1301",
		"fn f()->stock.Bin{return [stock.make(1),2];}":                                    "E1301",
		"fn f()->stock.Bin{return collect(->stock.map,[1],->stock.other);}":               "E1319",
		"fn f(x:stock.Bin)->Int{return len(gather(->stock.parse,x));}":                    "E1328",
		"module other{type Count=distinct Int;fn f(x:List<Count>)->stock.Bin{return x;}}": "E1301",
		"fn f(x:Result<stock.Bin>)->Result<stock.Locked>{return x;}":                      "E1301",
		"fn f(x:Record(xs:stock.Bin))->Int{return 0;}":                                    "E1313",
		"fn f(x:List<stock.Bin>)->Int{return 0;}":                                         "E1107",
		"fn f(x:stock.Bin)->List<stock.Count>{return [x];}":                               "E1305",
	} {
		_, d := core.Analyze(bins + body)
		if d == nil || d.Code != code {
			t.Errorf("%s expected %s got %v", body, code, d)
			continue
		}
		if strings.Contains(body, "Result<stock.Locked>") && !strings.Contains(d.Message, "value.ok[]") {
			t.Fatal(d)
		}
	}
}

func TestRoleListLimit(t *testing.T) {
	list := strings.Repeat("1,", core.MaxItems-1) + "1"
	prefix := bins + "fn main()->Int{let xs=collect(->stock.map,[" + list + "]);"
	for _, body := range []string{"return len(xs);}", "return len(push(xs,stock.make(0)));}"} {
		p, im := program(t, prefix+body)
		r := compare(t, p, im, core.MaxSteps)
		if strings.Contains(body, "push") {
			if r.Err == nil || r.Err.Code != "E2006" {
				t.Fatal(r)
			}
		} else if r.Err != nil || r.Value.I != core.MaxItems {
			t.Fatal(r)
		}
	}
}

func TestRoleListIsolation(t *testing.T) {
	src := bins + `
 module user {
  type Items=stock.Bin;
  fn forward(i:Int,x:stock.Count)->stock.Alias{return x;}
  fn checked(i:Int,x:stock.Alias)->Result<stock.Count>{succeed x;}
  fn pass(xs:Items)->Result<Items>{return gather(->checked,collect(->forward,xs));}
  fn witness(i:Int in 1..4)->Int ensures exact:result==i;{
   let xs=[stock.make(i)];
   return stock.first(valueOr(pass(xs),xs));
  }
 }
 fn main()->Int{return user.witness(3);}`
	p, im := program(t, src)
	if got := compare(t, p, im, core.MaxSteps); got.Err != nil || got.Value.I != 3 {
		t.Fatal(got)
	}
	if proof := prove.Verify(p, "user.witness"); proof.Status != "proof_unknown" {
		t.Fatal(proof)
	}
	api := p.ByName["user.pass"]
	lowered := ir.Lower(p)
	if api.Return != "Result<List<stock.Count>>" || api.Params[0].Type != "List<stock.Count>" {
		t.Fatal(core.Signature(api))
	}
	seen := false
	for _, fn := range lowered.Functions {
		if fn.Name == "user.pass" {
			seen = true
			if fn.Result != "Result<List<Int>>" || fn.Slots[0] != "List<Int>" {
				t.Fatal(fn)
			}
		}
		for _, op := range fn.Code {
			if op.Type.ContainsRole() {
				t.Fatal(op)
			}
		}
	}
	if !seen {
		t.Fatal("missing user.pass")
	}
}
