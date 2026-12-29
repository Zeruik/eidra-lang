package cli

import (
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Zeruik/eidra-lang/internal/bytecode"
	"github.com/Zeruik/eidra-lang/internal/core"
	"github.com/Zeruik/eidra-lang/internal/kernel"
	"github.com/Zeruik/eidra-lang/internal/linker"
	"github.com/Zeruik/eidra-lang/internal/ref"
	"github.com/Zeruik/eidra-lang/internal/value"
	"github.com/Zeruik/eidra-lang/internal/vm"
)

type caseTable struct {
	Digest string    `json:"stdinSha256"`
	Name   string    `json:"function"`
	Params []string  `json:"parameters"`
	Rows   []example `json:"rows"`
}
type example struct {
	ID       string `json:"id"`
	Rule     string `json:"requirement"`
	Call     string `json:"call"`
	Expected string `json:"expected"`
	args     []value.Value
	want     value.Value
}

func literal(s string) value.Value {
	if s == "true" || s == "false" {
		return value.Bool(s == "true")
	}
	if i, e := strconv.ParseInt(s, 10, 64); e == nil && strconv.FormatInt(i, 10) == s {
		return value.Int(i)
	}
	if t, e := strconv.Unquote(s); e == nil && utf8.ValidString(t) && strconv.Quote(t) == s {
		return value.Text(t)
	}
	return value.Value{}
}
func readCases(in io.Reader, target string) (*caseTable, *core.Diagnostic) {
	const limit = 16 << 10
	buf, err := io.ReadAll(io.LimitReader(in, limit+1))
	if err != nil || len(buf) > limit || !utf8.Valid(buf) {
		return nil, usage("expected UTF-8 cases up to 16384 bytes")
	}
	lines := strings.Split(strings.TrimSuffix(strings.ReplaceAll(string(buf), "\r\n", "\n"), "\n"), "\n")
	h := strings.Split(lines[0], " ")
	if len(h) < 3 || len(h) > 3+core.MaxArgs || h[0] != "oracle/1" || h[1] != target || !core.ValidName(h[2]) || len(lines) < 2 || len(lines) > 33 {
		return nil, usage("expected oracle/1 ENTRY:TARGET FUNCTION PARAM... and 1..32 rows")
	}
	t := &caseTable{Digest: core.Digest(string(buf)), Name: h[2], Params: h[3:]}
	seen := map[string]bool{}
	for i, line := range lines[1:] {
		fields := strings.Split(line, "\t")
		bad := usage(fmt.Sprintf("invalid oracle line %d: expected unique id, arguments, expected literal and requirement", i+2))
		desc := fields[len(fields)-1]
		if len(fields) != len(h) || !core.ValidName(fields[0]) || seen[fields[0]] || strings.TrimSpace(desc) == "" || strings.IndexFunc(desc, func(r rune) bool { return !unicode.IsPrint(r) }) >= 0 {
			return nil, bad
		}
		seen[fields[0]] = true
		n := len(fields) - 2
		x := example{ID: fields[0], Rule: desc, Call: t.Name + "(" + strings.Join(fields[1:n], ", ") + ")", Expected: fields[n], want: literal(fields[n])}
		if x.want.T == "" {
			return nil, bad
		}
		for _, s := range fields[1:n] {
			v := literal(s)
			if v.T == "" {
				return nil, bad
			}
			x.args = append(x.args, v)
		}
		t.Rows = append(t.Rows, x)
	}
	return t, nil
}
func (t *caseTable) check(p *core.Program) *core.Diagnostic {
	f := p.ByName[t.Name]
	if f == nil || f.Test || f.Task || f.Generic() || f.Module != "" || len(f.Params) != len(t.Params) {
		return usage("oracle needs a top-level pure concrete function with matching arity")
	}
	for _, x := range t.Rows {
		for i, a := range f.Params {
			if a.Name != t.Params[i] || a.Type != x.args[i].T {
				return usage(fmt.Sprintf("oracle %s: expected parameter %s %s at %d", x.ID, a.Name, a.Type, i+1))
			}
		}
		if x.want.T != f.Return {
			return usage("oracle " + x.ID + ": expected " + string(f.Return) + " result")
		}
	}
	return nil
}

type outcome struct {
	ID         string            `json:"id"`
	Engine     string            `json:"engine"`
	Status     string            `json:"status"`
	Steps      int               `json:"steps"`
	Alloc      int               `json:"alloc"`
	Actual     string            `json:"actual,omitempty"`
	Diagnostic *core.Diagnostic  `json:"diagnostic,omitempty"`
	Location   map[string]string `json:"location,omitempty"`
}

func (t *caseTable) run(g *linker.Program, texts map[string]string) []outcome {
	im := bytecode.Compile(g.AST)
	var results []outcome
	for _, engine := range []string{"ref", "vm"} {
		left := core.MaxSteps
		for _, x := range t.Rows {
			y := outcome{ID: x.ID, Engine: engine, Status: "not-run"}
			if left > 0 {
				var r value.Result
				if engine == "ref" {
					r = ref.Run(g.AST, t.Name, x.args, left)
				} else {
					r = vm.Run(im, t.Name, x.args, left)
				}
				y.Steps, y.Alloc = r.Steps, r.Alloc
				left -= r.Steps
				d := r.Err
				if d == nil {
					y.Actual = r.Value.String()
					if r.Value.T == core.Text {
						y.Actual = strconv.Quote(y.Actual)
					}
					y.Status = "matched"
					if r.Value.T != x.want.T || y.Actual != x.Expected {
						d = core.Error("E3105", "review", g.AST.ByName[t.Name].NameLoc, "oracle %s differed at observed entry", x.ID)
						if len(y.Actual) > 1024 {
							y.Actual = "oversize literal sha256=" + core.Digest(y.Actual)
						}
					}
				}
				if d != nil {
					y.Status = "failed"
					if d.Phase == "limit" {
						y.Status = "incomplete"
						left = 0
					}
					local := *d
					unit, span := g.Locate(d.Span)
					local.Span = span
					y.Location = unitLocation(texts, unit)
					y.Diagnostic = local.At(texts[unit])
				}
			}
			results = append(results, y)
		}
	}
	return results
}

type selectorDetail struct {
	Clauses      []string       `json:"clauses"`
	HelperDigest string         `json:"helperSha256"`
	Excluded     map[string]int `json:"excludedByFirstFalse,omitempty"`
}

func (obs *observation) details(g *linker.Program) {
	p := obs.Contract
	if p.Selector == nil {
		return
	}
	h := g.AST.ByName[p.Selector.Helper]
	obs.Detail = &selectorDetail{HelperDigest: core.Digest(g.Source[h.Loc.Start:h.Loc.End])}
	f := g.AST.ByName[p.Function]
	for _, group := range [][]core.Clause{f.Requires, f.Ensures} {
		for _, c := range group {
			obs.Detail.Clauses = append(obs.Detail.Clauses, strconv.Quote(g.Source[c.Loc.Start:c.Loc.End]))
		}
	}
	if p.Status == "proved-in-subset" {
		obs.Detail.Excluded = kernel.SelectorExclusions(g.AST, g.AST.ByName[p.Function])
	}
}
