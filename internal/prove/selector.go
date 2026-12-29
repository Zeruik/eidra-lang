package prove

import (
	"fmt"
	"strings"

	"github.com/Zeruik/eidra-lang/internal/core"
	"github.com/Zeruik/eidra-lang/internal/kernel"
	"github.com/Zeruik/eidra-lang/internal/ref"
	"github.com/Zeruik/eidra-lang/internal/value"
	"github.com/Zeruik/eidra-lang/internal/witness"
)

func verifySelector(p *core.Program, f *core.Func, r Report) Report {
	r.Rule = witness.SelectorRule
	helper, d := kernel.SelectorProfile(p, f)
	if d != nil {
		r.Diagnostic = d
		return r
	}
	alphabet := []value.Value{
		{T: core.IntResult, B: true}, {T: core.IntResult, B: true, I: 1},
		{T: core.IntResult, S: "a"}, {T: core.IntResult, S: "b"},
	}
	r.Selector = &witness.Selector{Helper: helper}
	for _, a := range alphabet {
		r.Selector.Alphabet = append(r.Selector.Alphabet, a.String())
	}
	for _, cs := range [][]core.Clause{f.Requires, f.Ensures} {
		for _, c := range cs {
			r.Obligations = append(r.Obligations, f.Obligation(c.ID))
		}
	}
	r.Size = 16 << (len(f.Params) - 2)
	args := make([]value.Value, len(f.Params))
	seenSuccess, seenFailure, invoked := false, false, false
	for i := 0; i < r.Size; i++ {
		k := i
		for j := len(args) - 1; j >= 2; j-- {
			args[j] = value.Bool(k%2 == 1)
			k /= 2
		}
		args[0], args[1] = alphabet[k/4], alphabet[k%4]
		res, skip, called := ref.TraceTrial(p, f.Key(), args, core.MaxSteps)
		r.Checked++
		if res.Err != nil {
			if res.Err.Code != "E2101" {
				return r.unknown(res.Err.Span, "selector trial did not complete")
			}
			if !kernel.ConfirmSelectorFailure(p.Source, f.Key(), i, res.Err.Obligation) {
				return r.unknown(res.Err.Span, "selector failure was not independently reproduced")
			}
			names := make(map[string]any)
			var display, actual []string
			mod := "sample_" + core.Digest(p.Source)[:12]
			for j, a := range args {
				names[f.Params[j].Name] = a.Data()
				display = append(display, a.String())
				if j < 2 {
					actual = append(actual, fmt.Sprintf("%s.item(%d)", mod, []int{k / 4, k % 4}[j]))
				} else {
					actual = append(actual, a.String())
				}
			}
			r.Status = "counterexample"
			r.Diagnostic = res.Err
			r.Counterexample = &Failure{names, f.Key() + "(" + strings.Join(display, ", ") + ")"}
			r.ReplayModule = fmt.Sprintf(`module %s {
    export type Sample = distinct Int;
    fn item(k: Int) -> Result<Sample> {
        if k == 2 { fail "a"; }
        if k == 3 { fail "b"; }
        succeed wrap(-> Sample, k);
    }
}
`, mod)
			r.ReplayCall = f.Key() + "(" + strings.Join(actual, ", ") + ")"
			return r
		}
		if skip {
			r.rows = append(r.rows, "-")
			continue
		}
		invoked = invoked || called
		seenSuccess = seenSuccess || res.Value.B
		seenFailure = seenFailure || !res.Value.B
		r.Accepted++
		r.rows = append(r.rows, res.Value.String())
	}
	if !invoked || !seenSuccess || !seenFailure {
		return r.unknown(f.NameLoc, "need helper invocation and both admitted success and error")
	}
	rec := witness.Receipt{Schema: witness.Schema, Rule: r.Rule, Function: r.Function, Edition: core.Edition, Source: core.Digest(p.Source), Selector: r.Selector, Obligations: r.Obligations, Size: r.Size, Accepted: r.Accepted, Rows: r.rows}
	raw := rec.Bytes()
	if _, d := kernel.Verify(p.Source, f.Key(), raw); d != nil {
		r.Diagnostic = d
		return r
	}
	r.Receipt = raw
	r.ReceiptDigest = core.Digest(string(raw))
	r.Status = "proved-in-subset"
	return r
}
