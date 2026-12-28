package cli

import (
	"strings"

	"github.com/Zeruik/eidra-lang/internal/core"
	"github.com/Zeruik/eidra-lang/internal/safe"
)

func init() { handlers["fmt"] = format }
func format(o Options, r Report, p *core.Program) Report {
	s, d := core.Format(p.Source)
	if d != nil {
		return r.Failure(d, 1)
	}
	if o.Check {
		if o.Out != "" {
			return r.Failure(usage("choose --check or --out"), 2)
		}
		if s != p.Source {
			return r.Failure(core.Error("E1501", "format", core.Span{}, "formatting differs").Suggest("Preview with eidra fmt FILE.eidra."), 1)
		}
		return r.OK("formatted", "tokens", "format OK\n", map[string]bool{"changed": false})
	}
	if o.Out != "" {
		if !strings.HasSuffix(o.Out, ".eidra") {
			return r.Failure(usage("use an .eidra output"), 2)
		}
		if d := safe.Write(o.Out, []byte(s)); d != nil {
			return r.Failure(d, 2)
		}
		return r.OK("formatted", "tokens", "wrote formatted source\n", map[string]any{"changed": s != p.Source, "sha256": core.Digest(s)})
	}
	return r.OK("formatted", "tokens", s, map[string]any{"changed": s != p.Source, "source": s})
}
