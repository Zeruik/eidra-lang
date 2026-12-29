package service

import (
	"encoding/json"
	"github.com/Zeruik/eidra-lang/internal/linker"
	"github.com/Zeruik/eidra-lang/internal/prove"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/Zeruik/eidra-lang/internal/core"
)

type point struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}
type textRange struct {
	Start point `json:"start"`
	End   point `json:"end"`
}
type document struct {
	typeSymbols []M
	projections []core.Projection
	imports     bool
	defs        []definition
	source      string
	version     int
	p           *core.Program
	points      []point
}

func (d *document) index() {
	// Every byte gets a position so producing many rename edits is linear.
	d.points = make([]point, len(d.source)+1)
	pos := point{}
	for i, r := range d.source {
		for j := 0; j < utf8.RuneLen(r); j++ {
			d.points[i+j] = pos
		}
		if r == '\n' {
			pos.Line++
			pos.Character = 0
		} else if r > 0xffff {
			pos.Character += 2
		} else {
			pos.Character++
		}
	}
	d.points[len(d.source)] = pos
}
func (d *document) span(s core.Span) textRange { return textRange{d.points[s.Start], d.points[s.End]} }
func (d *document) offset(p point) int {
	i := sort.Search(len(d.points), func(i int) bool {
		q := d.points[i]
		return q.Line > p.Line || q.Line == p.Line && q.Character >= p.Character
	})
	if i >= len(d.points) || d.points[i] != p {
		return -1
	}
	return i
}
func (d *document) reference(pos point) *core.Reference {
	if d.p == nil {
		return nil
	}
	off := d.offset(pos)
	for i, r := range d.p.Refs {
		if off >= r.Use.Start && off < r.Use.End {
			return &d.p.Refs[i]
		}
	}
	return nil
}
func (s *session) publish(uri string, items []M) {
	s.send(M{"jsonrpc": "2.0", "method": "textDocument/publishDiagnostics", "params": M{"uri": uri, "diagnostics": items}})
}
func (s *session) update(uri, src string, version int) {
	if old := s.documents[uri]; old != nil && old.version > version {
		return
	}
	defer s.relink(uri)
	occupied := 0
	for key, doc := range s.documents {
		if key != uri {
			occupied += len(doc.source)
		}
	}
	if len(src) > core.MaxSource || occupied+len(src) > 2*core.MaxSource || len(s.documents) >= 8 && s.documents[uri] == nil {
		delete(s.documents, uri)
		s.publish(uri, []M{{"range": textRange{}, "severity": 1, "source": "eidra", "code": "E1502", "message": "Document budget exceeded"}})
		return
	}
	p, diag := core.Analyze(src)
	doc := &document{source: src, p: p, version: version}
	if p != nil {
		doc.projections = p.Projections
	}
	doc.index()
	s.documents[uri] = doc
	if dir, name := sibling(uri); diag != nil && dir != "" && linker.Name(name) && linker.HasImports(src) {
		doc.imports = true
		return
	}
	items := []M{}
	if diag != nil {
		msg := diag.Message
		if diag.Hint != "" {
			msg += " " + diag.Hint
		}
		items = append(items, M{"range": doc.span(diag.Span), "severity": 1, "source": "eidra", "code": diag.Code, "message": msg})
	}
	s.publish(uri, items)
}

type docParams struct {
	LinkedSnapshot bool
	TextDocument   struct {
		URI     string
		Text    string
		Version int
	}
	Position       point
	NewName        string
	ContentChanges []struct {
		Text  string
		Range *textRange
	}
}

func (s *session) lsp(r request) (any, *rpcError) {
	if r.Method == "exit" {
		s.exit = true
		return nil, nil
	}
	if s.stopped {
		return nil, &rpcError{-32600, "Server shut down"}
	}
	if r.Method == "initialize" {
		if s.started || len(r.ID) == 0 {
			return nil, invalidParams()
		}
		s.started = true
		return M{"serverInfo": M{"name": "eidra", "version": core.Version}, "capabilities": M{
			"experimental": M{"eidraVerify": 1, "eidraVerifyOpen": 1}, "positionEncoding": "utf-16", "textDocumentSync": 1, "hoverProvider": true,
			"definitionProvider": true, "renameProvider": M{"prepareProvider": true},
			"completionProvider":         M{"triggerCharacters": []string{"."}},
			"documentFormattingProvider": true, "documentSymbolProvider": true,
		}}, nil
	}
	if !s.started {
		return nil, &rpcError{-32002, "Initialize first"}
	}
	switch r.Method {
	case "shutdown":
		s.stopped = true
		return nil, nil
	case "initialized", "$/cancelRequest", "$/setTrace":
		return nil, nil
	}
	if !strings.HasPrefix(r.Method, "textDocument/") {
		return nil, unknown()
	}
	var a docParams
	if json.Unmarshal(r.Params, &a) != nil || a.TextDocument.URI == "" || len(a.TextDocument.URI) > 2048 {
		return nil, invalidParams()
	}
	uri := a.TextDocument.URI
	d := s.documents[uri]
	switch r.Method {
	case "textDocument/didOpen":
		s.update(uri, a.TextDocument.Text, a.TextDocument.Version)
		return nil, nil
	case "textDocument/didChange":
		if len(a.ContentChanges) != 1 || a.ContentChanges[0].Range != nil {
			delete(s.documents, uri)
			s.relink(uri)
			s.publish(uri, []M{{"range": textRange{}, "severity": 1, "source": "eidra", "code": "E1503", "message": "Full text synchronization required"}})
			return nil, invalidParams()
		}
		s.update(uri, a.ContentChanges[0].Text, a.TextDocument.Version)
		return nil, nil
	case "textDocument/didClose":
		defer s.relink(uri)
		delete(s.documents, uri)
		s.publish(uri, []M{})
		return nil, nil
	}
	if d == nil {
		return nil, invalidParams()
	}
	switch r.Method {
	case "textDocument/eidraVerify":
		if d.imports {
			if a.LinkedSnapshot && len(r.ID) > 0 && d.version == a.TextDocument.Version {
				return s.verifyOpen(uri, d, a.Position)
			}
			return nil, &rpcError{-32602, "Verify the linked snapshot with the CLI"}
		}
		if len(r.ID) == 0 || d.version != a.TextDocument.Version || d.p == nil {
			return nil, invalidParams()
		}
		ref := d.reference(a.Position)
		off := d.offset(a.Position)
		var target *core.Func
		for _, f := range d.p.Functions {
			if ref != nil && ref.Function && ref.Decl == f.NameLoc {
				target = f
				break
			}
			if off >= f.Loc.Start && off < f.Loc.End {
				target = f
			}
		}
		if target == nil {
			return nil, invalidParams()
		}
		report := prove.Verify(d.p, target.Key())
		result := M{"version": d.version, "sourceSha256": core.Digest(d.source), "declaration": d.span(target.NameLoc), "verification": report}
		if diag := report.Diagnostic; diag != nil {
			result["range"] = d.span(diag.Span)
		}
		return result, nil
	case "textDocument/formatting":
		if d.imports {
			return []M{}, nil
		}
		formatted, diag := core.Format(d.source)
		if diag != nil {
			return nil, &rpcError{-32602, diag.Message}
		}
		if formatted == d.source {
			return []M{}, nil
		}
		return []M{{"range": d.span(core.Span{End: len(d.source)}), "newText": formatted}}, nil
	case "textDocument/documentSymbol":
		list := append([]M{}, d.typeSymbols...)
		if d.p != nil {
			for _, a := range d.p.Aliases {
				list = append(list, M{"name": a.Key(), "kind": 5, "range": d.span(a.Loc), "selectionRange": d.span(a.Loc)})
			}
			for _, f := range d.p.Functions {
				list = append(list, M{"name": f.Key(), "kind": 12, "range": d.span(f.Loc), "selectionRange": d.span(f.NameLoc)})
			}
		}
		return list, nil
	case "textDocument/completion":
		off := d.offset(a.Position)
		for _, pr := range d.projections {
			if off >= pr.Loc.Start && off <= pr.Loc.End {
				return fieldItems(pr.Shape), nil
			}
		}
		if shape := s.partialField(uri, d, off); shape.Record() {
			return fieldItems(shape), nil
		}
		if aliases := s.aliasItems(uri, d, off); len(aliases) > 0 {
			return aliases, nil
		}
		items := []M{}
		for _, word := range []string{"fn", "task", "module", "let", "var", "set", "if", "else", "while", "for", "in", "break", "continue", "assert", "return", "requires", "ensures", "invariant", "decreases", "test", "show", "len", "text", "push", "split", "csvTable", "csvRows", "csvFields", "csvIssue", "csvLine", "parseInt", "foldBy", "collect", "gather", "admit", "match", "record", "Record", "IntResult", "Result", "try", "succeed", "fail", "readInt", "okInt", "errInt", "isOk", "errorCode", "valueOr", "Int", "Text", "Bool", "List"} {
			items = append(items, M{"label": word, "kind": 14})
		}
		if d.p != nil {
			for _, f := range d.p.Functions {
				if !f.Test {
					items = append(items, M{"label": f.Key(), "detail": core.Signature(f), "kind": 3})
				}
			}
		}
		return items, nil
	case "textDocument/hover", "textDocument/definition", "textDocument/prepareRename", "textDocument/rename":
		if r.Method == "textDocument/hover" {
			off := d.offset(a.Position)
			for _, pr := range d.projections {
				if off >= pr.Loc.Start && off < pr.Loc.End {
					for _, f := range pr.Shape.Fields() {
						if f.Name == d.source[pr.Loc.Start:pr.Loc.End] {
							return M{"contents": M{"kind": "plaintext", "value": f.Name + ": " + string(f.Type)}, "range": d.span(pr.Loc)}, nil
						}
					}
				}
			}
		}
		if d.imports && (r.Method == "textDocument/definition" || r.Method == "textDocument/hover") {
			off := d.offset(a.Position)
			for _, def := range d.defs {
				if off >= def.use.Start && off < def.use.End {
					if r.Method == "textDocument/hover" {
						return M{"contents": M{"kind": "plaintext", "value": def.detail}, "range": d.span(def.use)}, nil
					}
					return M{"uri": def.uri, "range": def.loc}, nil
				}
			}
		}
		ref := d.reference(a.Position)
		if ref == nil {
			return nil, nil
		}
		// A single-document rename cannot migrate other open call sites.
		if !ref.Function && (r.Method == "textDocument/prepareRename" || r.Method == "textDocument/rename") {
			for _, other := range s.documents {
				if other == d {
					continue
				}
				for _, def := range other.defs {
					if def.uri == uri && def.loc == d.span(ref.Decl) {
						if r.Method == "textDocument/prepareRename" {
							return nil, nil
						}
						return nil, &rpcError{-32602, "Rename would leave labelled arguments in another open document"}
					}
				}
			}
		}
		switch r.Method {
		case "textDocument/hover":
			return M{"contents": M{"kind": "plaintext", "value": ref.Detail}, "range": d.span(ref.Use)}, nil
		case "textDocument/definition":
			return M{"uri": uri, "range": d.span(ref.Decl)}, nil
		case "textDocument/prepareRename":
			if ref.Scope == core.AliasScope || ref.Function && ref.Name == "main" {
				return nil, nil
			}
			return M{"range": d.span(ref.Use), "placeholder": ref.Name}, nil
		default:
			return d.rename(uri, ref, a.NewName)
		}
	}
	return nil, unknown()
}
func (d *document) rename(uri string, ref *core.Reference, name string) (any, *rpcError) {
	if ref.Scope == core.AliasScope || !core.ValidName(name) || core.Builtin(name) || ref.Function && (ref.Name == "main" || name == "main" || core.Extension(name)) {
		return nil, invalidParams()
	}
	var spans []core.Span
	for _, x := range d.p.Refs {
		if x.Decl == ref.Decl {
			spans = append(spans, x.Use)
		} else if x.Name == name && (x.Function == ref.Function && (ref.Function || x.Scope == ref.Scope)) {
			return nil, &rpcError{-32602, "Rename could capture another binding"}
		}
	}
	if len(spans) > 2048 {
		return nil, &rpcError{-32602, "Rename edit budget exceeded"}
	}
	sort.Slice(spans, func(i, j int) bool { return spans[i].Start < spans[j].Start })
	var next strings.Builder
	edits := []M{}
	cursor := 0
	for _, loc := range spans {
		next.WriteString(d.source[cursor:loc.Start])
		next.WriteString(name)
		cursor = loc.End
		edits = append(edits, M{"range": d.span(loc), "newText": name})
	}
	next.WriteString(d.source[cursor:])
	if _, diag := core.Analyze(next.String()); diag != nil {
		return nil, &rpcError{-32602, diag.Message}
	}
	return M{"changes": M{uri: edits}}, nil
}
