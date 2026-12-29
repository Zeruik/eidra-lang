// Package review compares typed declarations without treating textual similarity
// or a producer's green status as evidence of unchanged behavior.
package review

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/Zeruik/eidra-lang/internal/core"
	"github.com/Zeruik/eidra-lang/internal/prove"
	"github.com/Zeruik/eidra-lang/internal/witness"
)

type Change struct {
	Key    string `json:"key"`
	Kind   string `json:"kind"`
	Before string `json:"before,omitempty"`
	After  string `json:"after,omitempty"`
	Review bool   `json:"requiresReview"`
}
type Difference struct {
	Function string         `json:"function"`
	Checked  int            `json:"checked"`
	Inputs   map[string]any `json:"inputs,omitempty"`
	Before   string         `json:"before,omitempty"`
	After    string         `json:"after,omitempty"`
}

func expression(x *core.Expr) any {
	if x == nil {
		return nil
	}
	parts := []any{x.Op, x.Type, x.Value}
	if x.Collect != nil {
		parts = append(parts, x.Collect.Mapper.Name, x.Collect.Keep.Name)
	}
	if x.Op == "list" || x.Op == "index" {
		parts[2] = ""
	}
	for _, a := range x.Args {
		parts = append(parts, expression(a))
	}
	return parts
}
func hash(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return core.Digest(string(b))
}
func outline(p *core.Program) map[string]string {
	out := map[string]string{}
	for _, a := range p.Aliases {
		if a.Public {
			out[a.Key()+"/type"] = hash(a.Expanded)
		}
	}
	for _, f := range p.Functions {
		name := f.Key()
		out[name+"/signature"] = hash(core.Signature(f))
		var order []string
		clause := func(kind, id, path string, e *core.Expr) {
			key := name + "/" + kind + "/" + id
			out[key] = hash([]any{path, expression(e)})
			order = append(order, key)
		}
		for _, c := range f.Requires {
			clause("requires", c.ID, "", c.Value)
		}
		for _, c := range f.Ensures {
			clause("ensures", c.ID, "", c.Value)
		}
		var walk func([]*core.Stmt, string) []any
		walk = func(ss []*core.Stmt, path string) []any {
			var parts []any
			for i, s := range ss {
				here := fmt.Sprintf("%s/%d", path, i)
				x := expression(s.Value)
				if s.Op == "try" || s.Op == "succeed" || s.Op == "fail" {
					out[name+"/outcome/"+here] = hash([]any{s.Op, x})
				}
				if s.Op == "break" || s.Op == "continue" {
					out[name+"/transfer/"+here] = hash(s.Op)
				}
				if s.Op == "assert" {
					clause("assert", s.ID, here, s.Value)
				}
				child := here
				if s.Op == "for" {
					x = []any{x, s.Binding.Name, s.Traversal.Position.Name}
				}
				if s.Op == "if" || s.Op == "while" || s.Op == "for" {
					child = hash([]string{here, s.Op, hash(x)})
				}
				for _, c := range s.Invariants {
					clause("invariant", c.ID, child, c.Value)
				}
				if s.Decreases != nil {
					clause("decreases", here, child, s.Decreases)
				}
				parts = append(parts, []any{s.Op, s.Binding.Name, s.Binding.Type, s.ID, x, walk(s.Then, child+"T"), walk(s.Else, child+"F")})
			}
			return parts
		}
		body := walk(f.Body, "")
		if f.Test {
			out[name+"/test"] = hash(body)
		} else {
			out[name+"/body"] = hash(body)
		}
		if len(order) > 0 {
			out[name+"/obligation-order"] = hash(order)
		}
	}
	return out
}

func Diff(old, next *core.Program) []Change {
	a, b := outline(old), outline(next)
	var keys []string
	for k := range a {
		keys = append(keys, k)
	}
	for k := range b {
		if _, ok := a[k]; !ok {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	changes := []Change{}
	for _, k := range keys {
		if a[k] == b[k] {
			continue
		}
		kind := "modified"
		if a[k] == "" {
			kind = "added"
		} else if b[k] == "" {
			kind = "removed"
		}
		_, section, _ := strings.Cut(k, "/")
		review := section != "body" && kind != "added"
		if kind == "added" && old.ByName[strings.SplitN(k, "/", 2)[0]] != nil {
			review = true
		}
		changes = append(changes, Change{k, kind, a[k], b[k], review})
	}
	return changes
}

// Compare checks observable return values on exactly the same declared domain.
// Only independently replayed complete tables may enter the comparison.
func Compare(old, next *core.Program, name string) (Difference, *core.Diagnostic) {
	diff := Difference{Function: name}
	a, b := old.ByName[name], next.ByName[name]
	if a == nil || b == nil || core.Signature(a) != core.Signature(b) {
		return diff, core.Error("E4200", "compare", core.Span{}, "a shared target and identical signature are required")
	}
	var rows [2][]string
	for i, p := range []*core.Program{old, next} {
		r := prove.Verify(p, name)
		if r.Status != "proved-in-subset" {
			return diff, core.Error("E4201", "compare", core.Span{}, "both targets must have a complete replayed table").Suggest("Run verify on each target first.")
		}
		var rec witness.Receipt
		if err := json.Unmarshal(r.Receipt, &rec); err != nil || len(rec.Rows) != r.Size {
			panic("invalid internal receipt")
		}
		rows[i] = rec.Rows
	}
	for n, v := range rows[0] {
		diff.Checked++
		if rows[1][n] == v {
			continue
		}
		diff.Before, diff.After = v, rows[1][n]
		diff.Inputs = map[string]any{}
		k := n
		for j := len(a.Params) - 1; j >= 0; j-- {
			x := a.Params[j]
			if x.Type == core.Bool {
				diff.Inputs[x.Name] = k%2 == 1
				k /= 2
			} else {
				width := int(x.Range.Hi - x.Range.Lo + 1)
				diff.Inputs[x.Name] = x.Range.Lo + int64(k%width)
				k /= width
			}
		}
		break
	}
	return diff, nil
}
