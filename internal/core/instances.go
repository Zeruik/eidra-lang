package core

import "sort"

const MaxRoleInstances = 256

type RoleInstance struct {
	Function string `json:"function"`
	Role     Type   `json:"role"`
}

type roleSeed struct {
	RoleInstance
	loc Span
}

type roleGraph struct {
	seeds []roleSeed
	edges map[string][]string
}

func (g *roleGraph) call(caller, target string, role Type, loc Span) {
	if role == roleVar {
		if g.edges == nil {
			g.edges = make(map[string][]string)
		}
		g.edges[caller] = append(g.edges[caller], target)
		return
	}
	g.seeds = append(g.seeds, roleSeed{RoleInstance{target, role}, loc})
}

// Propagate only distinct substitutions. Keep the concrete source location
// through private forwarding calls, even across cycles.
func (g *roleGraph) finish(p *Program) *Diagnostic {
	if len(g.seeds) == 0 {
		return nil
	}
	seen := map[RoleInstance]bool{}
	var queue []roleSeed
	add := func(s roleSeed) {
		if seen[s.RoleInstance] {
			return
		}
		if len(queue) == MaxRoleInstances {
			panic(Error("E1339", "limit", s.loc, "entry exceeds %d distinct role instances at %s with T = %s", MaxRoleInstances, s.Function, s.Role).Suggest("Split independent role pipelines into separate entries."))
		}
		seen[s.RoleInstance] = true
		queue = append(queue, s)
	}
	for _, s := range g.seeds {
		add(s)
	}
	for i := 0; i < len(queue); i++ {
		s := queue[i]
		for _, target := range g.edges[s.Function] {
			add(roleSeed{RoleInstance{target, s.Role}, s.loc})
		}
	}
	for _, s := range queue {
		p.RoleInstances = append(p.RoleInstances, s.RoleInstance)
	}
	sort.Slice(p.RoleInstances, func(i, j int) bool {
		a, b := p.RoleInstances[i], p.RoleInstances[j]
		if a.Function == b.Function {
			return a.Role < b.Role
		}
		return a.Function < b.Function
	})
	return nil
}
