package service

import (
	"sort"
	"strings"

	"github.com/Zeruik/eidra-lang/internal/core"
	"github.com/Zeruik/eidra-lang/internal/linker"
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
		for _, r := range graph.References(name) {
			dep, loc := graph.Locate(r.Decl)
			target := dir + dep + ".eidra"
			if other := s.documents[target]; other != nil {
				doc.defs = append(doc.defs, definition{r.Use, target, other.span(loc)})
			}
		}
		s.publish(uri, []M{})
	}
}

type definition struct {
	use core.Span
	uri string
	loc textRange
}
