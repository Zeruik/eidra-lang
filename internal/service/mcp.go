package service

import (
	"encoding/json"
	"strings"

	"github.com/Zeruik/eidra-lang/internal/core"
	"github.com/Zeruik/eidra-lang/internal/prove"
)

const mcpVersion = "2025-06-18"

func tool(name, description string, verify bool) M {
	properties := M{"source": M{"type": "string", "maxLength": core.MaxSource}}
	if verify {
		properties["function"] = M{"type": "string", "maxLength": 161}
	}
	return M{"name": name, "description": description, "inputSchema": M{"type": "object", "additionalProperties": false, "properties": properties, "required": []string{"source"}}, "annotations": M{"readOnlyHint": true, "destructiveHint": false, "idempotentHint": true, "openWorldHint": false}}
}
func (s *session) mcp(r request) (any, *rpcError) {
	switch r.Method {
	case "initialize":
		if s.started || len(r.ID) == 0 {
			return nil, invalidParams()
		}
		s.started = true
		return M{"protocolVersion": mcpVersion, "capabilities": M{"tools": M{"listChanged": false}}, "serverInfo": M{"name": "eidra-lang", "version": core.Version}}, nil
	case "notifications/initialized", "notifications/cancelled":
		return nil, nil
	case "ping":
		return M{}, nil
	}
	if !s.started {
		return nil, &rpcError{-32002, "Initialize first"}
	}
	switch r.Method {
	case "tools/list":
		return M{"tools": []M{
			tool("eidra_check", "Check inline Eidra source for type and effect errors.", false),
			tool("eidra_verify", "Independently replay the finite contract of an inline function.", true),
			tool("eidra_format", "Return token-preserving formatted source. Writes no files.", false),
		}}, nil
	case "tools/call":
		var p struct {
			Name      string
			Arguments map[string]json.RawMessage
		}
		if json.Unmarshal(r.Params, &p) != nil {
			return nil, invalidParams()
		}
		var source, name string
		for k, v := range p.Arguments {
			if len(v) == 0 || v[0] != '"' {
				return nil, invalidParams()
			}
			switch k {
			case "source":
				if json.Unmarshal(v, &source) != nil {
					return nil, invalidParams()
				}
			case "function":
				if p.Name != "eidra_verify" || json.Unmarshal(v, &name) != nil || len(name) > 161 {
					return nil, invalidParams()
				}
			default:
				return nil, invalidParams()
			}
		}
		if _, ok := p.Arguments["source"]; !ok || len(source) > core.MaxSource {
			return nil, invalidParams()
		}
		data := M{"schema": "eidra.tool/1", "version": core.Version, "sourceSha256": core.Digest(source)}
		failed := false
		switch p.Name {
		case "eidra_check", "eidra_verify":
			program, d := core.Analyze(source)
			if d != nil {
				data["diagnostic"] = d
				data["status"] = "error"
				failed = true
			} else if p.Name == "eidra_verify" {
				check := prove.Verify(program, name)
				if check.Diagnostic != nil {
					check.Diagnostic.At(source)
				}
				data["status"] = check.Status
				data["verification"] = check
				failed = check.Status != "proved-in-subset"
			} else {
				data["status"] = "checked"
			}
		case "eidra_format":
			formatted, d := core.Format(source)
			if d != nil {
				data["diagnostic"] = d
				data["status"] = "error"
				failed = true
			} else {
				data["status"] = "formatted"
				data["source"] = formatted
			}
		default:
			return nil, invalidParams()
		}
		raw, _ := json.Marshal(data)
		return M{"content": []M{{"type": "text", "text": strings.TrimSpace(string(raw))}}, "structuredContent": data, "isError": failed}, nil
	}
	return nil, unknown()
}
