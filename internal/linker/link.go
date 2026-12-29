// Package linker composes explicitly supplied edition 1 texts. No file I/O.
package linker

import (
	"strings"

	"github.com/Zeruik/eidra-lang/internal/core"
)

const MaxUnits = 8

type Unit struct {
	Types    map[string]core.Type `json:"types,omitempty"`
	Exported map[string]bool      `json:"-"`
	API      []string             `json:"api,omitempty"`
	Name     string               `json:"name"`
	Digest   string               `json:"sha256"`
	Imports  []string             `json:"imports"`
	Offset   int                  `json:"byteOffset"`
	Size     int                  `json:"bytes"`
}
type Program struct {
	Units  []*Unit       `json:"units"`
	Source string        `json:"-"`
	AST    *core.Program `json:"-"`
}
type Issue struct {
	Unit string
	D    *core.Diagnostic
}

func Name(s string) bool {
	return core.ValidName(s) && s[0] >= 'a' && s[0] <= 'z' && strings.ToLower(s) == s
}
func (p *Program) Locate(s core.Span) (string, core.Span) {
	for _, u := range p.Units {
		if s.Start >= u.Offset && s.End <= u.Offset+u.Size {
			return u.Name, core.Span{Start: s.Start - u.Offset, End: s.End - u.Offset}
		}
	}
	return "", core.Span{}
}
func (p *Program) References(name string) []core.Reference {
	var refs []core.Reference
	for _, r := range p.AST.Refs {
		unit, use := p.Locate(r.Use)
		if unit == name {
			r.Use = use
			refs = append(refs, r)
		}
	}
	return refs
}
func HasImports(src string) bool {
	t, d := core.Lex(src, false)
	return d == nil && len(t) > 3 && (t[3].Raw == "import" || t[3].Raw == "expose")
}

func Link(entry string, texts map[string]string) (*Program, *Issue) {
	p := &Program{}
	state := map[string]int{}
	var path []string
	public := map[string]map[string]bool{}
	deps := map[string]map[string]bool{}
	var out strings.Builder
	out.WriteString("edition 1;\n")
	total := 0
	var visit func(string) *Issue
	visit = func(name string) *Issue {
		src := texts[name]
		fail := func(d *core.Diagnostic) *Issue { return &Issue{name, d.At(src)} }
		bad := func(span core.Span, msg string) *Issue { return fail(core.Error("E1600", "link", span, "%s", msg)) }
		total += len(src)
		if !Name(name) || len(state) >= MaxUnits || total > core.MaxSource {
			return bad(core.Span{}, "invalid unit name or graph budget exceeded")
		}
		state[name] = 1
		path = append(path, name)
		defer func() { path = path[:len(path)-1] }()
		deps[name] = map[string]bool{}
		t, d := core.Lex(src, false)
		if d != nil {
			return fail(d)
		}
		if len(t) < 4 || t[0].Kind != "edition" || t[1].Raw != "1" || t[2].Kind != ";" {
			return bad(t[0].Loc, "expected edition 1;")
		}
		u := &Unit{Name: name, Digest: core.Digest(src), Size: len(src), Imports: []string{}}
		i := 3
		body := []byte(src)
		// Preserve all original byte offsets. Each input is parsed independently.
		blank := func(start, end int) {
			for j := start; j < end; j++ {
				if body[j] != '\n' && body[j] != '\r' {
					body[j] = ' '
				}
			}
		}
		for t[i].Raw == "import" {
			if i+3 >= len(t) || !Name(t[i+1].Raw) || t[i+2].Kind != ";" {
				return bad(t[i].Loc, "expected import name;")
			}
			dep := t[i+1].Raw
			loc := t[i+1].Loc
			if deps[name][dep] {
				return bad(loc, "duplicate import "+dep)
			}
			if state[dep] == 1 {
				return bad(loc, "import cycle: "+strings.Join(append(path, dep), " -> "))
			}
			if _, ok := texts[dep]; !ok {
				return fail(core.Error("E1601", "link", loc, "missing unit %s.eidra", dep).Suggest("Open the sibling in the editor or explicitly list it in --units."))
			}
			deps[name][dep] = true
			u.Imports = append(u.Imports, dep)
			blank(t[i].Loc.Start, t[i+2].Loc.End)
			i += 3
			if state[dep] == 0 {
				if err := visit(dep); err != nil {
					return err
				}
			}
		}
		var exposed []core.Token
		for t[i].Raw == "expose" {
			if i+3 >= len(t) || t[i+1].Kind != "name" || t[i+2].Kind != ";" {
				return bad(t[i].Loc, "expected expose functionName;")
			}
			if public[name] == nil {
				public[name] = map[string]bool{}
			}
			if public[name][t[i+1].Raw] {
				return bad(t[i+1].Loc, "duplicate export")
			}
			public[name][t[i+1].Raw] = true
			exposed = append(exposed, t[i+1])
			blank(t[i].Loc.Start, t[i+2].Loc.End)
			i += 3
		}
		unit, d := core.ParseUnitSyntax(string(body))
		if d != nil {
			return fail(d)
		}
		module := t[i].Kind == "module"
		if !module && len(exposed) > 0 {
			return bad(exposed[0].Loc, "exports require a module")
		}
		if name != entry || module {
			if !module || len(unit.Functions)+len(unit.Aliases) == 0 || t[i+1].Raw != name {
				return bad(t[i].Loc, "expected one nonempty module "+name)
			}
		}
		for j := i; j < len(t); j++ {
			if j != i && t[j].Kind == "module" {
				return bad(t[j].Loc, "only one module per unit")
			}
		}
		found := map[string]bool{}
		for _, f := range unit.Functions {
			if module && !f.Test && (public[name] == nil || public[name][f.Name]) {
				found[f.Name] = true
				// Signatures are filled only after resolving the complete closure.
			}
			if module && f.Module != name {
				return bad(f.NameLoc, "declaration outside module")
			}
		}
		u.Exported = found
		for _, token := range exposed {
			if !found[token.Raw] {
				return bad(token.Loc, "unknown exported function "+token.Raw)
			}
		}
		blank(t[0].Loc.Start, t[2].Loc.End)
		out.WriteString("// eidra.link/1 " + name + " " + u.Digest + "\n")
		u.Offset = out.Len()
		out.Write(body)
		out.WriteByte('\n')
		if out.Len() > core.MaxSource {
			return bad(core.Span{}, "linked source exceeds 256 KiB")
		}
		p.Units = append(p.Units, u)
		state[name] = 2
		return nil
	}
	if issue := visit(entry); issue != nil {
		return nil, issue
	}
	p.Source = out.String()
	var d *core.Diagnostic
	p.AST, d = core.Analyze(p.Source)
	if d != nil {
		name, loc := p.Locate(d.Span)
		if name == "" {
			name = entry
		}
		d.Span = loc
		return nil, &Issue{name, d.At(texts[name])}
	}
	for _, u := range p.Units {
		for _, f := range p.AST.Functions {
			if f.Module == u.Name && u.Exported[f.Name] {
				u.API = append(u.API, core.Signature(f))
			}
		}
		for _, a := range p.AST.Aliases {
			if a.Module == u.Name && a.Public {
				if u.Types == nil {
					u.Types = map[string]core.Type{}
				}
				u.Types[a.Name] = a.Expanded
			}
		}
	}
	for _, r := range p.AST.Refs {
		if !r.Function && r.Scope != core.AliasScope {
			continue
		}
		from, loc := p.Locate(r.Use)
		to, _ := p.Locate(r.Decl)
		if r.Function && from != to && deps[from][to] && public[to] != nil && !public[to][r.Name] {
			return nil, &Issue{from, core.Error("E1603", "link", loc, "%s.%s is internal to its module", to, r.Name).At(texts[from])}
		}
		if from != to && !deps[from][to] {
			return nil, &Issue{from, core.Error("E1602", "link", loc, "explicit import of %s required", to).At(texts[from])}
		}
	}
	return p, nil
}
