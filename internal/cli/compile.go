package cli

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/Zeruik/eidra-lang/internal/bytecode"
	"github.com/Zeruik/eidra-lang/internal/core"
	"github.com/Zeruik/eidra-lang/internal/ir"
	"github.com/Zeruik/eidra-lang/internal/safe"
)

func init() {
	handlers["ir"] = compile
	handlers["compile"] = compile
}
func obligations(p *core.Program) []string {
	out := []string{}
	for _, f := range p.Functions {
		for _, x := range f.Params {
			if x.Range != nil {
				out = append(out, f.Obligation("domain."+x.Name))
			}
		}
		for _, r := range f.Requires {
			out = append(out, f.Obligation(r.ID))
		}
		for _, r := range f.Ensures {
			out = append(out, f.Obligation(r.ID))
		}
		var walk func([]*core.Stmt)
		walk = func(ss []*core.Stmt) {
			for _, s := range ss {
				if s.Op == "assert" {
					out = append(out, f.Obligation(s.ID))
				}
				for _, r := range s.Invariants {
					out = append(out, f.Obligation(r.ID))
				}
				if s.Decreases != nil {
					out = append(out, f.Obligation("decreases"))
				}
				walk(s.Then)
				walk(s.Else)
			}
		}
		walk(f.Body)
	}
	return out
}

func compile(o Options, r Report, p *core.Program) Report {
	m := ir.Lower(p)
	if o.Command == "ir" {
		data, _ := json.MarshalIndent(m, "", "  ")
		data = append(data, '\n')
		if o.Out == "" {
			return r.OK("lowered", "compiler", string(data), m)
		}
		if !strings.HasSuffix(o.Out, ".eir") {
			return r.Failure(usage("IR output must end in .eir"), 2)
		}
		if d := safe.Write(o.Out, data); d != nil {
			return r.Failure(d, 2)
		}
		return r.OK("lowered", "compiler", "wrote IR\n", map[string]any{"bytes": len(data), "ir": ir.Version})
	}
	if o.Out == "" {
		o.Out = strings.TrimSuffix(o.File, ".eidra") + ".eib"
	}
	if !strings.HasSuffix(o.Out, ".eib") {
		return r.Failure(usage("output must end in .eib"), 2)
	}
	im := bytecode.Assemble(m)
	raw := bytecode.Encode(p.Source, im)
	manifest := map[string]any{
		"schema": "eidra.build/1", "tool": core.Version, "edition": core.Edition,
		"ir": ir.Version, "bytecode": bytecode.Version, "sourceSha256": r.Digest,
		"irSha256": hex.EncodeToString(im.IRDigest[:]), "artifactSha256": core.Digest(string(raw)),
		"bytes": len(raw), "flags": []string{"contracts-on", "embed-source", "no-optimization"},
		"obligations": obligations(p), "proof": "not-run", "tests": "not-run", "receipt": nil,
	}
	if len(p.RoleInstances) > 0 {
		manifest["roleInstances"] = p.RoleInstances
	}
	sidecar, _ := json.MarshalIndent(manifest, "", "  ")
	sidecar = append(sidecar, '\n')
	if o.Command == "build" && ordinary(o.Out) && ordinary(o.Out+".build.json") {
		before, d := safe.Read(o.Out, len(raw))
		meta, e := safe.Read(o.Out+".build.json", len(sidecar))
		if d == nil && e == nil && before == string(raw) && meta == string(sidecar) {
			return r.OK("unchanged", "compiler", "identical output pair\n", manifest)
		}
	}
	if d := safe.Pair(o.Out, raw, o.Out+".build.json", sidecar); d != nil {
		return r.Failure(d, 2)
	}
	return r.OK("compiled", "compiler", fmt.Sprintf("compiled %d bytes (includes source) + build manifest\n", len(raw)), manifest)
}
