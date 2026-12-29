package cli

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/Zeruik/eidra-lang/internal/core"
	"github.com/Zeruik/eidra-lang/internal/kernel"
	"github.com/Zeruik/eidra-lang/internal/linker"
	"github.com/Zeruik/eidra-lang/internal/prove"
)

func validTarget(s string) bool {
	parts := strings.Split(s, ".")
	return len(parts) <= 2 && core.ValidName(parts[0]) && core.ValidName(parts[len(parts)-1])
}
func validDigest(s string) bool {
	if s == "" {
		return true
	}
	_, err := hex.DecodeString(s)
	return len(s) == 64 && strings.ToLower(s) == s && err == nil
}

type observation struct {
	Linked   string       `json:"linkedSha256"`
	Contract prove.Report `json:"finite"`
	Tests    []Report     `json:"projectTests"`
}

func observe(roots []string, graphs map[string]*linker.Program, texts map[string]string, entry, target string) observation {
	g := graphs[entry]
	obs := observation{Linked: core.Digest(g.Source), Contract: prove.Verify(g.AST, target)}
	for _, engine := range []string{"ref", "vm"} {
		opts := Options{Command: "test", Engine: engine, Fuel: core.MaxSteps}
		t := projectBatch(opts, New("test"), roots, graphs, nil, texts)
		t.Command = "test:" + engine
		obs.Tests = append(obs.Tests, t)
	}
	return obs
}
func (obs observation) describe(b *strings.Builder, side string) int {
	p := obs.Contract
	fmt.Fprintf(b, "\n%s | %s\n  finite %s: %s", side, obs.Linked, p.Function, p.Status)
	code := 0
	switch p.Status {
	case "proved-in-subset":
		fmt.Fprintf(b, " | %s | %d/%d admissible | receipt %s", p.Rule, p.Accepted, p.Size, p.ReceiptDigest)
		if c := p.Coverage; c != nil {
			fmt.Fprintf(b, " | %d excluded, %d bypassed, %d called", c.Excluded, c.Bypassed, c.Called)
		}
	case "counterexample":
		code = 1
		if p.Counterexample != nil {
			fmt.Fprintf(b, " | %s", p.Counterexample.Call)
		}
	default:
		code = 3
	}
	if d := p.Diagnostic; d != nil {
		fmt.Fprintf(b, " | %s %s", d.Code, d.Message)
	}
	b.WriteByte('\n')
	for _, t := range obs.Tests {
		fmt.Fprintf(b, "  %s: ", t.Command)
		if d := t.Diagnostic; d != nil {
			if d.Code == "E3101" || d.Phase == "limit" {
				if code == 0 {
					code = 3
				}
			} else {
				code = 1
			}
			fmt.Fprintf(b, "%s%s %s %s", t.Plain, d.Code, d.Message, d.Obligation)
			if d.Start != nil {
				fmt.Fprintf(b, " (%d:%d)", d.Start.Line, d.Start.Column)
			}
			b.WriteByte('\n')
		} else {
			b.WriteString(t.Plain)
		}
	}
	return code
}
func projectReview(o Options, r Report, roots []string, old, next map[string]*linker.Program, texts, candidate map[string]string, impact map[string]any, issue *core.Diagnostic, summary string) Report {
	entry, target, _ := strings.Cut(o.Function, ":")
	var b strings.Builder
	fmt.Fprintf(&b, "Caller compilation accepted: %t\n%s", issue == nil, summary)
	before := observe(roots, old, texts, entry, target)
	exit := before.describe(&b, "baseline")
	body := map[string]any{"schema": "eidra.review/1", "tool": core.Version, "manifest": o.File, "manifestSha256": r.Digest, "entry": entry, "target": target, "fuelPerSuite": core.MaxSteps, "impact": impact, "before": before, "after": nil, "behaviorEquivalent": "unknown", "contractImplication": "unknown", "provider": "reference enumeration + independent source kernel", "baselineReceiptOnCandidate": "not-run"}
	if issue != nil {
		exit = 1
		body["rejection"] = issue
		fmt.Fprintf(&b, "\ncandidate not run: %s %s\n", issue.Code, issue.Message)
	} else {
		after := observe(roots, next, candidate, entry, target)
		body["after"] = after
		if c := after.describe(&b, "candidate"); c == 1 || exit == 0 {
			exit = c
		}
		replay := "unavailable"
		if raw := before.Contract.Receipt; before.Contract.Status == "proved-in-subset" && len(raw) > 0 {
			_, d := kernel.Verify(next[entry].Source, target, raw)
			replay = "accepted"
			if d != nil {
				replay = "rejected"
				body["replayDiagnostic"] = d
				if before.Linked == after.Linked {
					exit = 1
				}
			} else if before.Linked != after.Linked {
				exit = 1
				replay = "unexpected-acceptance"
			}
		}
		body["baselineReceiptOnCandidate"] = replay
		fmt.Fprintf(&b, "  baseline receipt on candidate: %s\n", replay)
	}
	encoded, err := json.Marshal(body)
	if err != nil {
		return r.Failure(usage("cannot encode evidence"), 2)
	}
	digest := core.Digest(string(encoded))
	data := map[string]any{"reportSha256": digest, "evidence": body}
	fmt.Fprintf(&b, "Behavior equivalence: unknown | Contract implication: unknown\nReport SHA256 %s\n", digest)
	if o.Expect != "" {
		data["matchesExpected"] = o.Expect == digest
		if o.Expect != digest {
			r.Data = data
			r.Plain = b.String()
			return r.Failure(core.Error("E3104", "review", core.Span{}, "review digest changed"), 1)
		}
		b.WriteString("Replay digest matched\n")
	}
	status := map[int]string{0: "checks-passed", 1: "rejected", 3: "incomplete"}[exit]
	r = r.OK(status, "layered", b.String(), data)
	r.Exit = exit
	return r
}
