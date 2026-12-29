package linker

import (
	"strings"
	"testing"
)

func TestExports(t *testing.T) {
	const stock = `edition 1; expose publicCount;
 module stock {
 fn privateCount(n:Int)->Int{return n;}
 fn publicCount(n:Int)->Int{return privateCount(n);}
 task send()->Int{return 0;}
 }`
	const app = `edition 1; import stock; fn main()->Int{return stock.publicCount(3);}`
	for _, tc := range []struct{ lib, app, code string }{
		{stock, app, ""},
		{stock, strings.Replace(app, "publicCount", "privateCount", 1), "E1603"},
		{strings.Replace(stock, "expose publicCount;", "", 1), strings.Replace(app, "publicCount", "privateCount", 1), ""},
		{strings.Replace(stock, "expose publicCount;", "expose send;", 1), strings.Replace(app, "publicCount(3)", "send()", 1), "E1401"},
		{strings.Replace(stock, "expose publicCount;", "expose publicCount; expose send;", 1), app, ""},
		{strings.Replace(stock, "expose publicCount;", "expose unknown;", 1), app, "E1600"},
		{stock, strings.Replace(app, "stock.publicCount(3)", "stock.publicCount(false)", 1), "E1301"},
	} {
		p, issue := Link("app", map[string]string{"stock": tc.lib, "app": tc.app})
		if tc.code != "" {
			if issue == nil || issue.D.Code != tc.code {
				t.Fatal(tc, issue)
			}
		} else if issue != nil || len(p.Units) != 2 || len(p.Units[0].API) == 0 {
			t.Fatal(tc, issue)
		}
	}
}
