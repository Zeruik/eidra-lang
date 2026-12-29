package cli

import (
	"github.com/Zeruik/eidra-lang/internal/core"
	"github.com/Zeruik/eidra-lang/internal/linker"
	"github.com/Zeruik/eidra-lang/internal/safe"
	"os"
	"strings"
)

// Bind a source span to the exact unit already supplied by the caller.
// This digest identifies its coordinates, not the entire dependency graph.
func unitLocation(texts map[string]string, unit string) map[string]string {
	loc := map[string]string{"unit": unit}
	if text, ok := texts[unit]; ok {
		loc["unitSha256"] = core.Digest(text)
	}
	return loc
}

func link(o Options, r Report) Report {
	if !strings.HasSuffix(o.File, ".eidra") || o.Units == "" || !strings.HasSuffix(o.Out, ".eidra") {
		return r.Failure(usage("link ENTRY.eidra --units a,b --out NEW.eidra"), 2)
	}
	entry := strings.TrimSuffix(o.File, ".eidra")
	names := append([]string{entry}, strings.Split(o.Units, ",")...)
	if len(names) > linker.MaxUnits {
		return r.Failure(usage("too many units"), 2)
	}
	texts := map[string]string{}
	left := core.MaxSource
	for _, name := range names {
		if _, dup := texts[name]; dup || !linker.Name(name) {
			return r.Failure(usage("expected unique lowercase sibling names"), 2)
		}
		file := name + ".eidra"
		st, err := os.Lstat(file)
		if err != nil || !st.Mode().IsRegular() {
			return r.Failure(usage("expected regular project file "+file), 2)
		}
		src, d := safe.Read(file, left)
		if d != nil {
			return r.Failure(d, 2)
		}
		texts[name] = src
		left -= len(src)
	}
	p, issue := linker.Link(entry, texts)
	if issue != nil {
		r.Data = unitLocation(texts, issue.Unit)
		r.Plain = issue.Unit + ".eidra\n"
		return r.Failure(issue.D, 1)
	}
	if len(p.Units) != len(names) {
		return r.Failure(usage("unit list contains unreachable files"), 2)
	}
	if d := safe.Write(o.Out, []byte(p.Source)); d != nil {
		return r.Failure(d, 2)
	}
	r.Digest = core.Digest(p.Source)
	return r.OK("linked", "static", "linked "+r.Digest+"\n", map[string]any{"schema": "eidra.link/1", "units": p.Units})
}
