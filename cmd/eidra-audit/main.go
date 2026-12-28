// Command eidra-audit accepts source, a target name and an untrusted receipt.
// It does not link the producer, VM, compiler back end or reference interpreter.
package main

import (
	"encoding/json"
	"os"
	"strings"

	"github.com/Zeruik/eidra-lang/internal/core"
	"github.com/Zeruik/eidra-lang/internal/kernel"
	"github.com/Zeruik/eidra-lang/internal/safe"
)

func main() {
	out := map[string]any{"schema": "eidra.audit/1", "status": "rejected", "tool": core.Version}
	finish := func(exit int, d *core.Diagnostic) {
		if d != nil {
			out["diagnostic"] = d
		}
		out["exit"] = exit
		if json.NewEncoder(os.Stdout).Encode(out) != nil {
			os.Exit(2)
		}
		os.Exit(exit)
	}
	if len(os.Args) != 4 || !strings.HasSuffix(os.Args[1], ".eidra") || !strings.HasSuffix(os.Args[3], ".receipt.json") {
		finish(2, core.Error("E3100", "usage", core.Span{}, "eidra-audit FILE.eidra FUNCTION FILE.receipt.json"))
	}
	s, d := safe.Read(os.Args[1], core.MaxSource)
	if d != nil {
		finish(2, d)
	}
	raw, d := safe.Read(os.Args[3], safe.MaxReceipt)
	if d != nil {
		finish(2, d)
	}
	rec, d := kernel.Verify(s, os.Args[2], []byte(raw))
	if d != nil {
		finish(1, d)
	}
	out["function"] = rec.Function
	out["sourceSha256"] = rec.Source
	out["receiptSha256"] = core.Digest(raw)
	out["status"] = "accepted"
	out["rule"] = rec.Rule
	out["domainSize"] = rec.Size
	out["admissible"] = rec.Accepted
	finish(0, nil)
}
