package service

import (
	"sort"
	"strings"

	"github.com/Zeruik/eidra-lang/internal/core"
	"github.com/Zeruik/eidra-lang/internal/linker"
	"github.com/Zeruik/eidra-lang/internal/prove"
)

func sibling(uri string) (string, string) {
	i := strings.LastIndexByte(uri, '/') + 1
	if i == 0 || !strings.HasSuffix(uri, ".eidra") {
		return "", ""
	}
	return uri[:i], strings.TrimSuffix(uri[i:], ".eidra")
}

// Recompute only open importers in this URI directory. No filesystem access.
func (s *session) relink(changed string) {
	dir, _ := sibling(changed)
	if dir == "" {
		return
	}
	texts := map[string]string{}
	var roots []string
	for uri, d := range s.documents {
		prefix, name := sibling(uri)
		if prefix != dir || !linker.Name(name) {
			continue
		}
		texts[name] = d.source
		if d.imports {
			roots = append(roots, name)
		}
	}
	sort.Strings(roots)
	for _, name := range roots {
		uri := dir + name + ".eidra"
		doc := s.documents[uri]
		doc.defs = nil
		doc.typeSymbols = nil
		doc.projections = nil
		graph, issue := linker.Link(name, texts)
		if issue != nil {
			d := issue.D
			loc := d.Span
			msg := d.Message
			if issue.Unit != name {
				loc = core.Span{}
				msg = issue.Unit + ".eidra: " + msg
			}
			if d.Hint != "" {
				msg += " " + d.Hint
			}
			s.publish(uri, []M{{"range": doc.span(loc), "severity": 1, "source": "eidra", "code": d.Code, "message": msg}})
			continue
		}
		for _, a := range graph.AST.Aliases {
			if owner, loc := graph.Locate(a.Loc); owner == name {
				doc.typeSymbols = append(doc.typeSymbols, M{"name": a.Key(), "kind": 5, "range": doc.span(loc), "selectionRange": doc.span(loc)})
			}
		}
		for _, pr := range graph.AST.Projections {
			unit, loc := graph.Locate(pr.Loc)
			if unit == name {
				doc.projections = append(doc.projections, core.Projection{Loc: loc, Shape: pr.Shape})
			}
		}
		for _, r := range graph.References(name) {
			dep, loc := graph.Locate(r.Decl)
			target := dir + dep + ".eidra"
			if other := s.documents[target]; other != nil {
				doc.defs = append(doc.defs, definition{r.Use, target, other.span(loc), r.Detail})
			}
		}
		s.publish(uri, []M{})
	}
}

type definition struct {
	use    core.Span
	uri    string
	loc    textRange
	detail string
}

func fieldItems(t core.Type) []M {
	var items []M
	for _, field := range t.Fields() {
		items = append(items, M{"label": field.Name, "detail": field.Type, "kind": 5})
	}
	return items
}

// Probe an unfinished selector with an impossible label. Only accept a type
// error at exactly that label. Never mutate open documents or load files.
func (s *session) partialField(uri string, d *document, off int) core.Type {
	if off < 1 {
		return ""
	}
	id := func(c byte) bool {
		return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
	}
	start, end := off, off
	for start > 0 && id(d.source[start-1]) {
		start--
	}
	if start == 0 || d.source[start-1] != '.' {
		return ""
	}
	for end < len(d.source) && id(d.source[end]) {
		end++
	}
	marker := strings.Repeat("_", 25)
	src := d.source[:start] + marker + d.source[end:]
	var diag *core.Diagnostic
	if d.imports {
		dir, name := sibling(uri)
		texts := map[string]string{}
		for key, other := range s.documents {
			prefix, n := sibling(key)
			if prefix == dir && linker.Name(n) {
				texts[n] = other.source
			}
		}
		texts[name] = src
		_, issue := linker.Link(name, texts)
		if issue == nil || issue.Unit != name {
			return ""
		}
		diag = issue.D
	} else {
		_, diag = core.Analyze(src)
	}
	if diag != nil && (diag.Code == "E1314" || diag.Code == "E1315") && diag.Span.Start == start && diag.Span.End == start+len(marker) {
		return diag.FieldShape
	}
	return ""
}

// verifyOpen builds a fresh graph only on explicit request. Never resolve a URI on disk.
func (s *session) verifyOpen(uri string, d *document, pos point) (any, *rpcError) {
	dir, entry := sibling(uri)
	texts := map[string]string{}
	for key, doc := range s.documents {
		prefix, name := sibling(key)
		if prefix == dir && linker.Name(name) {
			texts[name] = doc.source
		}
	}
	graph, issue := linker.Link(entry, texts)
	if issue != nil {
		return nil, &rpcError{-32602, "Open and correct the imported units before verifying"}
	}
	off := d.offset(pos)
	for _, f := range graph.AST.Functions {
		unit, loc := graph.Locate(f.Loc)
		if unit != entry || off < loc.Start || off >= loc.End {
			continue
		}
		_, decl := graph.Locate(f.NameLoc)
		versions := []M{}
		for _, u := range graph.Units {
			key := dir + u.Name + ".eidra"
			versions = append(versions, M{"uri": key, "version": s.documents[key].version, "sourceSha256": u.Digest})
		}
		r := prove.Verify(graph.AST, f.Key())
		result := M{"version": d.version, "sourceSha256": core.Digest(d.source), "linkedSha256": core.Digest(graph.Source), "units": versions, "declaration": d.span(decl), "verification": r}
		if diag := r.Diagnostic; diag != nil {
			origin, span := graph.Locate(diag.Span)
			if origin == entry {
				result["range"] = d.span(span)
			} else {
				result["range"] = d.span(decl)
			}
		}
		return result, nil
	}
	return nil, invalidParams()
}

// Resolve type completion from direct, already open imports only.
// Recheck the provider separately because the user's annotation may be incomplete.
func (s *session) aliasItems(uri string, d *document, off int) []M {
	if !d.imports || off < 2 || off > len(d.source) {
		return nil
	}
	ts, diag := core.Lex(d.source[:off], false)
	if diag != nil {
		return nil
	}
	i := len(ts) - 2
	if i >= 0 && ts[i].Kind == "name" {
		i--
	}
	if i < 3 || ts[i].Raw != "." || ts[i-1].Kind != "name" {
		return nil
	}
	switch ts[i-2].Raw {
	case ":", "->", "<":
	case "=":
		if i < 4 || ts[i-4].Raw != "type" {
			return nil
		}
	default:
		return nil
	}
	mod := ts[i-1].Raw
	direct := false
	for j := 3; j+2 < i && ts[j].Raw == "import" && ts[j+2].Raw == ";"; j += 3 {
		if ts[j+1].Raw == mod {
			direct = true
		}
	}
	if !direct || !linker.Name(mod) {
		return nil
	}
	dir, _ := sibling(uri)
	texts := map[string]string{}
	for key, doc := range s.documents {
		prefix, n := sibling(key)
		if prefix == dir && linker.Name(n) {
			texts[n] = doc.source
		}
	}
	if _, ok := texts[mod]; !ok {
		return nil
	}
	g, issue := linker.Link(mod, texts)
	if issue != nil {
		return nil
	}
	var items []M
	for _, a := range g.AST.Aliases {
		if a.Public && a.Module == mod {
			items = append(items, M{"label": a.Name, "detail": a.Detail(), "kind": 25})
		}
	}
	return items
}
