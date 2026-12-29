package core

import (
	"fmt"
	"strings"
	"testing"
)

func TestRoleClosure(t *testing.T) {
	var b strings.Builder
	b.WriteString("edition 1; module store {")
	for i := 0; i < 16; i++ {
		fmt.Fprintf(&b, "export type R%d=distinct Int;", i)
	}
	b.WriteString("}")
	for i := 0; i < 16; i++ {
		fmt.Fprintf(&b, "fn step%d<T:role>(x:T)->T{return step%d(x);}", i, (i+1)%16)
	}
	// A cycle has finite static reachability even if execution would exhaust depth.
	for i := 0; i < 16; i++ {
		fmt.Fprintf(&b, "fn seed%d(x:store.R%d)->store.R%d{return step0(step0(x));}", i, i, i)
	}
	b.WriteString("fn main()->Int{return 1;}")
	src := b.String()
	p, d := Analyze(src)
	if d != nil || len(p.RoleInstances) != MaxRoleInstances {
		t.Fatal(d)
	}
	// Add one reachable helper only for R0, via a concrete call.
	extra := "fn more<T:role>(x:T)->T{return x;}fn over(x:store.R0)->store.R0{return more(x);}"
	_, d = Analyze(src + extra)
	if d == nil || d.Code != "E1339" || src[d.Span.Start:d.Span.End] != "step0" || !strings.Contains(d.Message, "store.R15") {
		t.Fatal(d)
	}
	_, d = Analyze(src + "fn step1<T:role>(x:T)->T{return x;}")
	if d == nil || d.Code != "E1200" {
		t.Fatal(d)
	}
}
