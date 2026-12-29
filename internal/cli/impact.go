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
			if a.Generic() != b.Generic() {
				add("role-parameter")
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

// Stage every mapping before linking any consumer. User order never selects a winner.
func impact(o Options, r Report, roots, names []string, roles, texts map[string]string, graphs map[string]*linker.Program, affected map[string][]string, left int) Report {
	plan := map[string]string{}
	taken := map[string]bool{}
	for _, pair := range strings.Split(o.Replace, ",") {
		n, file, ok := strings.Cut(pair, "=")
		if !ok || roles[n] != "library" || !linker.Name(file) || roles[file] != "" {
			return r.Failure(usage("expected --replace library=unusedSiblingName[,library=unusedSiblingName]"), 2)
		}
		if plan[n] != "" || taken[file] {
			return r.Failure(usage("duplicate replacement library or candidate in "+pair), 2)
		}
		plan[n] = file
		taken[file] = true
		left += len(texts[n])
	}
	allowed := map[string]string{}
	var selected []string
	for _, n := range names {
		if roles[n] != "library" {
			continue
		}
		allowed[n] = texts[n]
		if file := plan[n]; file != "" {
			if !ordinary(file + ".eidra") {
				return r.Failure(usage("expected ordinary sibling "+file+".eidra"), 2)
			}
			src, d := safe.Read(file+".eidra", left)
			if d != nil {
				return r.Failure(d, 2)
			}
			allowed[n] = src
			left -= len(src)
			selected = append(selected, n)
		}
	}
	var plain, details strings.Builder
	rows := []map[string]any{}
	next := map[string]*linker.Program{}
	providers := map[string]*linker.Program{}
	var first *core.Diagnostic
	data := map[string]any{"schema": "eidra.impact/2", "behavior": "unknown", "proof": "not-run"}
	for _, entry := range roots {
		allowed[entry] = texts[entry]
		g, err := linker.Link(entry, allowed)
		delete(allowed, entry)
		old := graphs[entry]
		prev := core.Digest(old.Source)
		row := map[string]any{"entry": entry, "before": prev, "beforeGraph": edges(old)}
		if len(old.AST.RoleInstances) > 0 {
			row["beforeRoleInstances"] = old.AST.RoleInstances
		}
		rows = append(rows, row)
		if err != nil {
			file := err.Unit
			if plan[file] != "" {
				file = plan[file]
			}
			if first == nil {
				first = err.D
				data["unit"] = err.Unit
				data["file"] = file + ".eidra"
			}
			row["unit"] = err.Unit
			row["file"] = file + ".eidra"
			row["diagnostic"] = err.D
			row["status"] = "rejected"
			row["evidence"] = "unavailable"
			fmt.Fprintf(&details, "%s rejected via %s.eidra: %s %s\n", entry, file, err.D.Code, err.D.Message)
			continue
		}
		next[entry] = g
		for _, u := range g.Units {
			providers[u.Name] = g
		}
		row["afterGraph"] = edges(g)
		if len(old.AST.RoleInstances)+len(g.AST.RoleInstances) > 0 {
			row["afterRoleInstances"] = append([]core.RoleInstance{}, g.AST.RoleInstances...)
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
		fmt.Fprintf(&details, "%s compiled | evidence %s | linked %s\n", entry, evidence, strings.Join(unitNames(g), ", "))
		beforePaths, afterPaths := contractPaths(old.AST, g.AST), contractPaths(g.AST, old.AST)
		row["contractDependencies"] = map[string]pathReport{"before": beforePaths, "after": afterPaths}
		describePaths(&details, "baseline", beforePaths)
		describePaths(&details, "candidate", afterPaths)
	}
	if first == nil {
		for _, n := range names {
			if providers[n] == nil {
				first = usage("unreachable library " + n)
				break
			}
		}
	}
	libraries := []map[string]any{}
	for _, name := range selected {
		file := plan[name]
		old := graphs[affected[name][0]]
		before, oldImports := apiSurface(old, name)
		item := map[string]any{"library": name, "candidate": file, "beforeImports": oldImports, "sourceSha256": core.Digest(allowed[name])}
		libraries = append(libraries, item)
		provider := providers[name]
		// On consumer failure salvage typed interface differences when possible.
		if provider == nil {
			probe := roots[0]
			allowed[probe] = "edition 1; import " + name + "; fn main() -> Int { return 0; }"
			provider, _ = linker.Link(probe, allowed)
			delete(allowed, probe)
		}
		if provider == nil {
			item["surface"] = "unavailable"
			fmt.Fprintf(&plain, "%s interface unavailable\n", name)
			continue
		}
		after, newImports := apiSurface(provider, name)
		oldTypes, newTypes := publicTypes(old, name), publicTypes(provider, name)
		var typeChanges []string
		for k, t := range oldTypes {
			if newTypes[k] != t {
				typeChanges = append(typeChanges, k)
			}
		}
		for k := range newTypes {
			if oldTypes[k] == "" {
				typeChanges = append(typeChanges, k)
			}
		}
		if len(typeChanges) > 0 {
			slices.Sort(typeChanges)
			item["changedTypes"] = typeChanges
			item["beforeTypes"] = oldTypes
			item["afterTypes"] = newTypes
			fmt.Fprintf(&plain, "%s exported types changed: %v\n", name, typeChanges)
		}

		changes := apiDiff(before, after)
		contracts := contractDiff(old, provider, before, after)
		item["afterImports"] = newImports
		item["changes"] = changes
		item["contractEdits"] = contracts
		fmt.Fprintf(&plain, "%s imports %v -> %v | contract edits %v\n", name, oldImports, newImports, contracts)
		for _, v := range changes {
			fmt.Fprintf(&plain, "%s: %s\n  old %s\n  new %s\n", v.Symbol, strings.Join(v.Changes, ", "), v.Before, v.After)
		}
	}
	if len(libraries) == 1 {
		data["schema"] = "eidra.impact/1"
		for k, v := range libraries[0] {
			data[k] = v
		}
	} else {
		data["libraries"] = libraries
	}
	data["entries"] = rows
	data["accepted"] = first == nil
	if o.Command == "review" {
		candidate := map[string]string{}
		for n, body := range texts {
			candidate[n] = body
		}
		for n := range plan {
			candidate[n] = allowed[n]
		}
		return projectReview(o, r, roots, graphs, next, texts, candidate, data, first, plain.String()+details.String())
	}
	r.Plain = plain.String() + details.String() + "behavior unknown | proof not run\n"
	r.Data = data
	if first != nil {
		return r.Failure(first, 1)
	}
	return r.OK("compiled", "compiler", r.Plain, data)
}

func publicTypes(g *linker.Program, name string) map[string]core.Type {
	for _, u := range g.Units {
		if u.Name == name {
			return u.Types
		}
	}
	return nil
}
func edges(g *linker.Program) map[string][]string {
	result := map[string][]string{}
	for _, u := range g.Units {
		result[u.Name] = u.Imports
	}
	return result
}
func unitNames(g *linker.Program) []string {
	var names []string
	for _, u := range g.Units {
		names = append(names, u.Name)
	}
	return names
}

// Clause identity is scoped to a retained public function. Include kind and
// order so moving a condition across a boundary cannot disappear.
func clauseTokens(src string, clauses []core.Clause) []string {
	var out []string
	for _, c := range clauses {
		tokens, d := core.Lex(src[c.Loc.Start:c.Loc.End], false)
		if d != nil {
			return []string{src[c.Loc.Start:c.Loc.End]}
		}
		for _, t := range tokens {
			out = append(out, t.Raw)
		}
	}
	return out
}
func contractDiff(old, next *linker.Program, before, after map[string]*core.Func) []string {
	edits := []string{}
	for key, a := range before {
		b := after[key]
		if b == nil {
			continue
		}
		if !slices.Equal(clauseTokens(old.Source, a.Requires), clauseTokens(next.Source, b.Requires)) {
			edits = append(edits, key+" requires")
		}
		if !slices.Equal(clauseTokens(old.Source, a.Ensures), clauseTokens(next.Source, b.Ensures)) {
			edits = append(edits, key+" ensures")
		}
	}
	slices.Sort(edits)
	return edits
}
