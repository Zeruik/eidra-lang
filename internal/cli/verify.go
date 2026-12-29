package cli

import (
	"fmt"
	"strings"

	"github.com/Zeruik/eidra-lang/internal/core"
	"github.com/Zeruik/eidra-lang/internal/kernel"
	"github.com/Zeruik/eidra-lang/internal/prove"
	"github.com/Zeruik/eidra-lang/internal/safe"
)

func init() {
	handlers["verify"] = verify
	handlers["audit"] = audit
	handlers["replay"] = replay
}
func verify(o Options, r Report, p *core.Program) Report {
	proof := prove.Verify(p, o.Function)
	r.Status = proof.Status
	r.Data = proof
	r.Trust = "unproved"
	if d := proof.Diagnostic; d != nil {
		if proof.Counterexample != nil {
			r.Plain = "counterexample: " + proof.Counterexample.Call + "\n"
			if proof.Selector != nil {
				r.Plain += "Finite representative row only. Use replay to construct a synthetic role.\n"
			}
			r.Trust = "witness"
			return r.Failure(d.At(p.Source), 1)
		}
		r.Plain = "proof_unknown\n"
		return r.Failure(d.At(p.Source), 3)
	}
	if proof.Status != "proved-in-subset" || len(proof.Receipt) == 0 {
		return New(o.Command).Failure(usage("missing verified receipt"), 3)
	}
	if o.Out != "" {
		if !strings.HasSuffix(o.Out, ".receipt.json") {
			return New(o.Command).Failure(usage("use .receipt.json for proof output"), 2)
		}
		if d := safe.Write(o.Out, proof.Receipt); d != nil {
			return New(o.Command).Failure(d, 2)
		}
	}
	msg := fmt.Sprintf("proved-in-subset %s | %d/%d admissible | independent replay OK\n", proof.Function, proof.Accepted, proof.Size)
	if s := proof.Selector; s != nil {
		msg += fmt.Sprintf("%s representatives %v | helper %s | no owner or caller proof\n", proof.Rule, s.Alphabet, s.Helper)
	}
	if c := proof.Coverage; c != nil {
		msg += fmt.Sprintf("%d excluded | %d early returns | %d policy calls\n", c.Excluded, c.Bypassed, c.Called)
	}
	return r.OK(proof.Status, "finite-replay", msg, proof)
}
func audit(o Options, r Report, p *core.Program) Report {
	if o.Receipt == "" || !strings.HasSuffix(o.Receipt, ".receipt.json") {
		return r.Failure(usage("provide --receipt FILE.receipt.json"), 2)
	}
	name, d := prove.Select(p, o.Function)
	if d != nil {
		return r.Failure(d, 2)
	}
	raw, d := safe.Read(o.Receipt, safe.MaxReceipt)
	if d != nil {
		return r.Failure(d, 2)
	}
	rec, d := kernel.Verify(p.Source, name, []byte(raw))
	if d != nil {
		return r.Failure(d, 1)
	}
	return r.OK("accepted", "finite-replay", fmt.Sprintf("accepted %s | %d/%d admissible\n", name, rec.Accepted, rec.Size), map[string]any{
		"rule": rec.Rule, "function": name, "admissible": rec.Accepted, "domainSize": rec.Size, "receiptSha256": core.Digest(raw),
	})
}
func replay(o Options, r Report, p *core.Program) Report {
	proof := prove.Verify(p, o.Function)
	if proof.Counterexample == nil {
		r.Status = "unavailable"
		if proof.Diagnostic != nil {
			return r.Failure(proof.Diagnostic.At(p.Source), 3)
		}
		return r.Failure(core.Error("E4002", "replay", core.Span{}, "no counterexample to replay"), 1)
	}
	name := "regression_" + r.Digest[:12]
	call := proof.Counterexample.Call
	if proof.ReplayCall != "" {
		call = proof.ReplayCall
	}
	block := proof.ReplayModule + fmt.Sprintf("\ntest %s {\n    let observed = %s;\n}\n", name, call)
	full := p.Source + "\n" + block
	if _, d := core.Analyze(full); d != nil {
		return r.Failure(d, 1)
	}
	if o.Out != "" {
		if !strings.HasSuffix(o.Out, ".eidra") {
			return r.Failure(usage("use .eidra for regression output"), 2)
		}
		if d := safe.Write(o.Out, []byte(full)); d != nil {
			return r.Failure(d, 2)
		}
	}
	return r.OK("generated", "regression", block, map[string]any{"test": block, "call": call, "sourceWithTestSha256": core.Digest(full)})
}
