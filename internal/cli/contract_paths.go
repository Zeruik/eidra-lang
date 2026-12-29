package cli

import (
	"fmt"
	"sort"
	"strings"

	"github.com/Zeruik/eidra-lang/internal/core"
)

type contractPath struct {
	Obligation string   `json:"obligation"`
	Kind       string   `json:"kind"`
	Calls      []string `json:"calls"`
}
type pathReport struct {
	Count int            `json:"count"`
	Paths []contractPath `json:"paths"`
}

// Multi-source BFS visits each called function at most once. Never follow a
// string that merely looks like a name, or a declaration's own editor reference.
func contractPaths(p, other *core.Program) pathReport {
	type call struct {
		at     int
		target string
	}
	uses := map[string][]call{}
	reverse := map[string][]string{}
	declarations := map[core.Span]string{}
	next := map[string]string{}
	distance := map[string]int{}
	var queue []string
	for _, f := range p.Functions {
		if f.Test {
			continue
		}
		k := f.Key()
		declarations[f.NameLoc] = k
		g := other.ByName[k]
		if g == nil || g.Test || core.Signature(f) != core.Signature(g) || p.Source[f.Loc.Start:f.Loc.End] != other.Source[g.Loc.Start:g.Loc.End] {
			queue = append(queue, k)
			distance[k] = 1
		}
	}
	for _, r := range p.Refs {
		if !r.Function || r.Use == r.Decl {
			continue
		}
		k, ok := declarations[r.Decl]
		if !ok {
			continue
		}
		uses[r.Scope] = append(uses[r.Scope], call{r.Use.Start, k})
		reverse[k] = append(reverse[k], r.Scope)
	}
	for i := 0; i < len(queue); i++ {
		k := queue[i]
		for _, caller := range reverse[k] {
			if distance[caller] != 0 {
				continue
			}
			next[caller] = k
			distance[caller] = distance[k] + 1
			queue = append(queue, caller)
		}
	}
	out := pathReport{Paths: []contractPath{}}
	for _, f := range p.Functions {
		if f.Test {
			continue
		}
		calls := uses[f.Key()]
		sort.SliceStable(calls, func(i, j int) bool { return calls[i].at < calls[j].at })
		visit := func(kind string, clauses []core.Clause) {
			for _, c := range clauses {
				first := ""
				start := sort.Search(len(calls), func(i int) bool { return calls[i].at >= c.Loc.Start })
				for _, u := range calls[start:] {
					if u.at >= c.Loc.End {
						break
					}
					if distance[u.target] == 0 {
						continue
					}
					if first == "" || distance[u.target] < distance[first] {
						first = u.target
					}
				}
				if first == "" {
					continue
				}
				out.Count++
				if len(out.Paths) >= 32 {
					continue
				}
				path := contractPath{Obligation: f.Obligation(c.ID), Kind: kind}
				for k := first; k != ""; k = next[k] {
					path.Calls = append(path.Calls, k)
				}
				out.Paths = append(out.Paths, path)
			}
		}
		visit("requires", f.Requires)
		visit("ensures", f.Ensures)
	}
	return out
}

func describePaths(b *strings.Builder, side string, r pathReport) {
	if r.Count == 0 {
		return
	}
	fmt.Fprintf(b, "  %s static contract dependencies (%d of %d)\n", side, len(r.Paths), r.Count)
	for _, p := range r.Paths {
		fmt.Fprintf(b, "    %s %s -> %s\n", p.Kind, p.Obligation, strings.Join(p.Calls, " -> "))
	}
}
