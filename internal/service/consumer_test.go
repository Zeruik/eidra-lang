package service

import (
	"encoding/json"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/Zeruik/eidra-lang/internal/prove"
)

func TestOpenGraphSnapshot(t *testing.T) {
	s := session{writer: io.Discard, started: true, documents: map[string]*document{}}
	const dir = "file:///synthetic/"
	const owner = dir + "routing.eidra"
	const dep = dir + "deposit.eidra"
	text := func(unit string) string {
		b, err := os.ReadFile("../../examples/returns/" + unit + ".eidra")
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	src, leaf := text("routing"), text("deposit")
	s.update(owner, src, 1)
	s.update("file:///different/deposit.eidra", leaf, 1)
	verify := func(enabled bool, version int, want string) {
		t.Helper()
		params, _ := json.Marshal(M{"textDocument": M{"uri": owner, "version": version}, "position": point{4, 9}, "linkedSnapshot": enabled})
		response, err := s.lsp(request{ID: json.RawMessage("1"), Method: "textDocument/eidraVerify", Params: params})
		if want == "" {
			if err == nil || err.Code != -32602 {
				t.Fatal("stale or incomplete snapshot accepted")
			}
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		r := response.(M)
		if len(r["units"].([]M)) != 2 || r["verification"].(prove.Report).Status != want {
			t.Fatal("unexpected snapshot")
		}
	}
	verify(true, 1, "")
	s.update(dep, leaf, 1)
	verify(false, 1, "")
	verify(true, 2, "")
	verify(true, 1, "proved-in-subset")
	s.update(dep, strings.Replace(leaf, "cups * 25", "cups * 24", 1), 2)
	verify(true, 1, "proof_unknown")
	params, _ := json.Marshal(M{"textDocument": M{"uri": dep}})
	s.lsp(request{Method: "textDocument/didClose", Params: params})
	verify(true, 1, "")
}
