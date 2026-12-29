package cli

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Zeruik/eidra-lang/internal/bytecode"
	"github.com/Zeruik/eidra-lang/internal/core"
	"github.com/Zeruik/eidra-lang/internal/ir"
	"github.com/Zeruik/eidra-lang/internal/linker"
	"github.com/Zeruik/eidra-lang/internal/safe"
)

type apiDelta struct {
	Symbol  string   `json:"symbol"`
	Before  string   `json:"before,omitempty"`
	After   string   `json:"after,omitempty"`
	Changes []string `json:"changes"`
}

func apiSurface(g *linker.Program, name string) (map[string]*core.Func, []string) {
	out := map[string]*core.Func{}
	for _, u := range g.Units {
		if u.Name == name {
			for n := range u.Exported {
				key := name + "." + n
				out[key] = g.AST.ByName[key]
			}
			return out, u.Imports
		}
	}
	return out, nil
}
func apiDiff(before, after map[string]*core.Func) []apiDelta {
	var keys []string
	for k := range before {
		keys = append(keys, k)
	}
	for k := range after {
		if before[k] == nil {
			keys = append(keys, k)
		}
	}
	slices.Sort(keys)
	result := []apiDelta{}
	for _, k := range keys {
		a, b := before[k], after[k]
		d := apiDelta{Symbol: k}
		add := func(s string) { d.Changes = append(d.Changes, s) }
		if a != nil {
			d.Before = core.Signature(a)
		}
		if b != nil {
			d.After = core.Signature(b)
		}
		switch {
		case a == nil:
			add("added")
		case b == nil:
			add("removed")
		default:
			if a.Task != b.Task {
				if b.Task {
					add("requires-task")
				} else {
					add("now-pure")
				}
			}
			if a.Return != b.Return {
				add("return-type")
			}
			if len(a.Params) != len(b.Params) {
				add("arity")
			}
			for i := 0; i < min(len(a.Params), len(b.Params)); i++ {
				x, y := a.Params[i], b.Params[i]
				if x.Type != y.Type {
					add(fmt.Sprintf("parameter-%d-type", i+1))
				}
				if (x.Range == nil) != (y.Range == nil) || x.Range != nil && *x.Range != *y.Range {
					add(fmt.Sprintf("parameter-%d-proof-domain", i+1))
				}
				if x.Name != y.Name {
					add(fmt.Sprintf("parameter-%d-name", i+1))
				}
			}
		}
		if len(d.Changes) > 0 {
			result = append(result, d)
		}
	}
	return result
}

// Compare a checked provider in isolation before checking each frozen consumer.
// No replacement text or bytecode is written to the caller's directory.
func impact(o Options, r Report, roots, names []string, roles, texts map[string]string, graphs map[string]*linker.Program, affected map[string][]string, left int) Report {
	name, file, ok := strings.Cut(o.Replace, "=")
	if !ok || roles[name] != "library" || !linker.Name(file) || roles[file] != "" || !ordinary(file+".eidra") {
		return r.Failure(usage("expected --replace declaredLibrary=unusedSiblingName"), 2)
	}
	src, d := safe.Read(file+".eidra", left+len(texts[name]))
	if d != nil {
		return r.Failure(d, 2)
	}
	allowed := map[string]string{}
	for n, role := range roles {
		if role == "library" {
			allowed[n] = texts[n]
		}
	}
	allowed[name] = src
	probe := roots[0]
	allowed[probe] = "edition 1; import " + name + "; fn main() -> Int { return 0; }"
	provider, issue := linker.Link(probe, allowed)
	delete(allowed, probe)
	if issue != nil {
		r.Plain = "replacement via " + issue.Unit + "\n"
		r.Data = map[string]string{"unit": issue.Unit, "candidate": file, "behavior": "unknown"}
		return r.Failure(issue.D, 1)
	}
	before, oldImports := apiSurface(graphs[affected[name][0]], name)
	after, newImports := apiSurface(provider, name)
	changes := apiDiff(before, after)
	var plain strings.Builder
	fmt.Fprintf(&plain, "%s imports %v -> %v | behavior unknown\n", name, oldImports, newImports)
	for _, v := range changes {
		fmt.Fprintf(&plain, "%s: %s\n  old %s\n  new %s\n", v.Symbol, strings.Join(v.Changes, ", "), v.Before, v.After)
	}
	rows := []map[string]any{}
	used := map[string]bool{}
	var first *core.Diagnostic
	for _, entry := range roots {
		allowed[entry] = texts[entry]
		g, err := linker.Link(entry, allowed)
		delete(allowed, entry)
		prev := core.Digest(graphs[entry].Source)
		row := map[string]any{"entry": entry, "before": prev}
		rows = append(rows, row)
		if err != nil {
			if first == nil {
				first = err.D
			}
			row["unit"] = err.Unit
			row["diagnostic"] = err.D
			row["status"] = "rejected"
			row["evidence"] = "unavailable"
			fmt.Fprintf(&plain, "%s rejected via %s: %s %s\n", entry, err.Unit, err.D.Code, err.D.Message)
			continue
		}
		for _, u := range g.Units {
			used[u.Name] = true
		}
		raw := bytecode.Encode(g.Source, bytecode.Assemble(ir.Lower(g.AST)))
		digest := core.Digest(g.Source)
		evidence := "replay-required"
		if digest != prev {
			evidence = "stale"
		}
		row["status"] = "compiled"
		row["after"] = digest
		row["artifactSha256"] = core.Digest(string(raw))
		row["evidence"] = evidence
		fmt.Fprintf(&plain, "%s compiled | evidence %s\n", entry, evidence)
	}
	if first == nil {
		for _, n := range names {
			if !used[n] {
				first = usage("unreachable library " + n)
				break
			}
		}
	}
	data := map[string]any{"schema": "eidra.impact/1", "library": name, "candidate": file, "beforeImports": oldImports, "afterImports": newImports, "changes": changes, "entries": rows, "behavior": "unknown", "proof": "not-run"}
	r.Plain = plain.String()
	r.Data = data
	if first != nil {
		return r.Failure(first, 1)
	}
	return r.OK("compiled", "compiler", r.Plain, data)
}
