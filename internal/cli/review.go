package cli

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/Zeruik/eidra-lang/internal/core"
	"github.com/Zeruik/eidra-lang/internal/review"
	"github.com/Zeruik/eidra-lang/internal/safe"
)

func init() {
	handlers["guard"] = reviewFiles
	handlers["compare"] = reviewFiles
}
func reviewFiles(o Options, r Report, p *core.Program) Report {
	if !strings.HasSuffix(o.Other, ".eidra") {
		return r.Failure(usage("supply a second .eidra file"), 2)
	}
	src, d := safe.Read(o.Other, core.MaxSource)
	if d != nil {
		return r.Failure(d, 2)
	}
	next, d := core.Analyze(src)
	if d != nil {
		return r.Failure(d, 1)
	}
	data := map[string]any{"candidateSha256": core.Digest(src)}
	if o.Command == "compare" {
		if o.Function == "" {
			return r.Failure(usage("compare needs --function NAME"), 2)
		}
		diff, d := review.Compare(p, next, o.Function)
		if d != nil {
			r.Status = "proof_unknown"
			return r.Failure(d, 3)
		}
		data["comparison"] = diff
		if diff.Before != "" {
			args, _ := json.Marshal(diff.Inputs)
			msg := fmt.Sprintf("different %s %s | %s -> %s\n", diff.Function, args, diff.Before, diff.After)
			r = r.OK("different", "finite-replay", msg, data)
			r.Exit = 4
			return r
		}
		return r.OK("same-in-subset", "finite-replay", fmt.Sprintf("identical finite results on %d inputs\n", diff.Checked), data)
	}
	changes := review.Diff(p, next)
	data["changes"] = changes
	var msg strings.Builder
	need := false
	for _, c := range changes {
		fmt.Fprintln(&msg, c.Kind, c.Key)
		need = need || c.Review
	}
	if need {
		r = r.OK("review-required", "ast", msg.String(), data)
		r.Exit = 4
		return r
	}
	msg.WriteString("no protected syntax change\n")
	return r.OK("guard-clean", "ast", msg.String(), data)
}
