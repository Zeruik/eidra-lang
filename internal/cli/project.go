package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/Zeruik/eidra-lang/internal/core"
	"github.com/Zeruik/eidra-lang/internal/linker"
	"github.com/Zeruik/eidra-lang/internal/safe"
)

func ordinary(name string) bool {
	if !safe.Path(name) {
		return false
	}
	info, err := os.Lstat(name)
	return err == nil && info.Mode().IsRegular()
}

// Project checks all roots before invoking any handler. Only the chosen
// root's reachable graph is passed to that handler.
func project(o Options, r Report) Report {
	manifest := o.Project
	all := o.Command == "review" || o.Command == "project" || o.Command == "build" || o.Command == "test" && strings.HasSuffix(o.File, ".eidrap")
	if all {
		if manifest != "" {
			return r.Failure(usage("unexpected --project with manifest input"), 2)
		}
		manifest = o.File
	}
	base, ok := strings.CutSuffix(manifest, ".eidrap")
	if !ok || !linker.Name(base) || !ordinary(manifest) || o.Units != "" {
		return r.Failure(usage("expected one local NAME.eidrap and no --units"), 2)
	}
	raw, d := safe.Read(manifest, 4096)
	if d != nil {
		return r.Failure(d, 2)
	}
	lines := strings.Split(strings.TrimSuffix(strings.ReplaceAll(raw, "\r\n", "\n"), "\n"), "\n")
	if lines[0] != "project 1" || len(lines) > 1+linker.MaxUnits {
		return r.Failure(usage("expected project 1 with up to eight units"), 2)
	}
	roles := map[string]string{}
	var names, roots []string
	for i, line := range lines[1:] {
		role, name, _ := strings.Cut(line, " ")
		if !linker.Name(name) || roles[name] != "" || (role != "entry" && role != "library") {
			return r.Failure(usage(fmt.Sprintf("invalid or duplicate unit on line %d", i+2)), 2)
		}
		roles[name] = role
		names = append(names, name)
		if role == "entry" {
			roots = append(roots, name)
		}
	}
	target, source := strings.CutSuffix(o.File, ".eidra")
	if len(roots) == 0 || !all && (!source || roles[target] != "entry") {
		return r.Failure(usage("select a declared entry NAME.eidra"), 2)
	}
	texts := map[string]string{}
	left := core.MaxSource
	for _, name := range names {
		file := name + ".eidra"
		if !ordinary(file) {
			return r.Failure(usage("expected ordinary sibling "+file), 2)
		}
		text, d := safe.Read(file, left)
		if d != nil {
			return r.Failure(d, 2)
		}
		texts[name] = text
		left -= len(text)
	}
	graphs := map[string]*linker.Program{}
	affected := map[string][]string{}
	var plain strings.Builder
	used := map[string]bool{}
	reports := []map[string]any{}
	for _, entry := range roots {
		allowed := map[string]string{entry: texts[entry]}
		for key, body := range texts {
			if roles[key] == "library" {
				allowed[key] = body
			}
		}
		graph, issue := linker.Link(entry, allowed)
		if issue != nil {
			location := unitLocation(allowed, issue.Unit)
			location["entry"] = entry
			r.Data = location
			r.Plain = entry + " via " + issue.Unit + ".eidra\n"
			return r.Failure(issue.D, 1)
		}
		if f := graph.AST.ByName["main"]; f == nil || len(f.Params) > 0 || f.Test {
			return r.Failure(core.Error("E3102", "entry", core.Span{}, "%s requires main()", entry), 1)
		}
		graphs[entry] = graph
		for _, u := range graph.Units {
			used[u.Name] = true
			affected[u.Name] = append(affected[u.Name], entry)
		}
		digest := core.Digest(graph.Source)
		fmt.Fprintf(&plain, "%s checked (%d units) %s\n", entry, len(graph.Units), digest)
		reports = append(reports, map[string]any{"entry": entry, "sourceSha256": digest, "units": graph.Units})
		if len(graph.AST.RoleInstances) > 0 {
			reports[len(reports)-1]["roleInstances"] = graph.AST.RoleInstances
			for _, inst := range graph.AST.RoleInstances {
				fmt.Fprintf(&plain, "  %s<T = %s>\n", inst.Function, inst.Role)
			}
		}
	}
	for _, name := range names {
		if !used[name] {
			return r.Failure(usage("unreachable library "+name), 2)
		}
	}
	if o.Command == "review" {
		entry, target, ok := strings.Cut(o.Function, ":")
		if !ok || graphs[entry] == nil || !validTarget(target) || o.Replace == "" || !validDigest(o.Expect) {
			return r.Failure(usage("review needs --replace, --function entry:target and optional lowercase --expect SHA256"), 2)
		}
		r.Digest = core.Digest(raw)
	}
	if o.Replace != "" {
		return impact(o, r, roots, names, roles, texts, graphs, affected, left)
	}
	if o.Command == "project" {
		return r.OK("checked", "static", plain.String(), map[string]any{"schema": "eidra.project/1", "manifestSha256": core.Digest(raw), "entries": reports, "affectedEntries": affected})
	}
	if all {
		return projectBatch(o, r, roots, graphs, affected, texts)
	}
	chosen := graphs[target]
	r.Digest = core.Digest(chosen.Source)
	if o.Command == "link" {
		if !strings.HasSuffix(o.Out, ".eidra") {
			return r.Failure(usage("link needs --out NEW.eidra"), 2)
		}
		if d := safe.Write(o.Out, []byte(chosen.Source)); d != nil {
			return r.Failure(d, 2)
		}
		return r.OK("linked", "static", "linked "+r.Digest+"\n", map[string]any{"schema": "eidra.link/1", "units": chosen.Units})
	}
	return locateResult(handlers[o.Command](o, r, chosen.AST), target, chosen, texts)
}
func locateResult(result Report, target string, chosen *linker.Program, texts map[string]string) Report {
	if d := result.Diagnostic; d != nil && d.Span.End > d.Span.Start {
		if unit, loc := chosen.Locate(d.Span); unit != "" {
			d.Span = loc
			d.At(texts[unit])
			location := unitLocation(texts, unit)
			location["entry"] = target
			result.Data = location
			result.Plain = target + " via " + unit + ".eidra\n" + result.Plain
		}
	}
	return result
}

// Batch builds never trust old artifacts. A selection describes requested
// work, not a claim about which files actually changed.
func projectBatch(o Options, r Report, roots []string, graphs map[string]*linker.Program, affected map[string][]string, texts map[string]string) Report {
	selected := map[string]bool{}
	if o.Changed != "" {
		seen := map[string]bool{}
		for _, unit := range strings.Split(o.Changed, ",") {
			if seen[unit] || len(affected[unit]) == 0 {
				return r.Failure(usage("expected distinct declared units in --changed"), 2)
			}
			seen[unit] = true
			for _, entry := range affected[unit] {
				selected[entry] = true
			}
		}
	}
	var results []map[string]any
	var summary strings.Builder
	opts := o
	for _, entry := range roots {
		if o.Changed != "" && !selected[entry] {
			continue
		}
		graph := graphs[entry]
		item := New(o.Command)
		item.Digest = core.Digest(graph.Source)
		opts.File = entry + ".eidra"
		if o.Command == "test" {
			if opts.Fuel <= 0 {
				r.Data = map[string]any{"entry": entry, "completed": results}
				return r.Failure(core.Error("E3103", "limit", core.Span{}, "project fuel exhausted before %s", entry), 1)
			}
			item = execute(opts, item, graph.AST)
		} else {
			opts.Out = entry + "-" + core.Version + "-" + item.Digest + ".eib"
			item = compile(opts, item, graph.AST)
		}
		if item.Exit != 0 {
			item = locateResult(item, entry, graph, texts)
			item.Plain = summary.String() + entry + " failed\n" + item.Plain
			item.Data = map[string]any{"entry": entry, "completed": results, "location": item.Data}
			return item
		}
		row := map[string]any{"entry": entry, "sourceSha256": item.Digest, "report": item.Data}
		if o.Command == "test" {
			opts.Fuel -= item.Data.(map[string]any)["steps"].(int)
			fmt.Fprintf(&summary, "%s %s", entry, item.Plain)
		} else {
			row["image"] = opts.Out
			row["status"] = item.Status
			fmt.Fprintf(&summary, "%s %s %s\n", entry, item.Status, opts.Out)
		}
		results = append(results, row)
	}
	if o.Command == "test" {
		return r.OK("tested", "examples", summary.String(), map[string]any{"entries": results, "steps": o.Fuel - opts.Fuel})
	}
	return r.OK("compiled", "compiler", summary.String(), map[string]any{"entries": results, "selection": o.Changed})
}
