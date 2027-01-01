package mcpserver

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/segfaultshade/agentproof/internal/boundary"
	"github.com/segfaultshade/agentproof/internal/ingest"
	"github.com/segfaultshade/agentproof/internal/sim"
	"github.com/segfaultshade/agentproof/internal/solver"
	"github.com/segfaultshade/agentproof/internal/version"
)

type request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

func reply(w io.Writer, id json.RawMessage, result any) {
	out, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": id, "result": result})
	fmt.Fprintln(w, string(out))
}

func fail(w io.Writer, id json.RawMessage, msg string) {
	out, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": id, "error": map[string]any{"code": -32602, "message": msg}})
	fmt.Fprintln(w, string(out))
}

// Serve runs a minimal MCP stdio server exposing one tool: agentproof_scan.
// Any MCP client (Claude Code, Codex, Cursor, Gemini CLI, Copilot) can call it.
func Serve(in io.Reader, out io.Writer) error {
	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	for sc.Scan() {
		var r request
		if err := json.Unmarshal(sc.Bytes(), &r); err != nil {
			continue
		}
		switch r.Method {
		case "initialize":
			reply(out, r.ID, map[string]any{
				"protocolVersion": "2024-11-05",
				"capabilities":    map[string]any{"tools": map[string]any{}},
				"serverInfo":      map[string]any{"name": "agentproof", "version": version.Version},
			})
		case "tools/list":
			reply(out, r.ID, map[string]any{"tools": []any{map[string]any{
				"name":        "agentproof_scan",
				"description": "Prove what an AI agent with cloud access can actually do: blast radius, destructive and privesc actions, least-privilege boundary, re-simulation proof. Read-only, never reads credential values.",
				"inputSchema": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"config": map[string]any{"type": "string", "description": "Path to MCP or agent config JSON"},
						"policy": map[string]any{"type": "string", "description": "Path to IAM policy JSON"},
						"intent": map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Actions the agent is supposed to perform"},
					},
					"required": []string{"config", "policy"},
				},
			}}})
		case "tools/call":
			var p struct {
				Name      string `json:"name"`
				Arguments struct {
					Config string   `json:"config"`
					Policy string   `json:"policy"`
					Intent []string `json:"intent"`
				} `json:"arguments"`
			}
			if err := json.Unmarshal(r.Params, &p); err != nil || p.Name != "agentproof_scan" {
				fail(out, r.ID, "unknown tool")
				continue
			}
			cfg, err := ingest.ParseMCP(p.Arguments.Config)
			if err != nil {
				fail(out, r.ID, "config error: "+err.Error())
				continue
			}
			b, err := os.ReadFile(p.Arguments.Policy)
			if err != nil {
				fail(out, r.ID, "policy error: "+err.Error())
				continue
			}
			var pol solver.Policy
			if err := json.Unmarshal(b, &pol); err != nil {
				fail(out, r.ID, "policy parse: "+err.Error())
				continue
			}
			intent := p.Arguments.Intent
			if len(intent) == 0 {
				intent = []string{"s3:GetObject", "ec2:DescribeInstances"}
			}
			before := sim.Simulate([]solver.Policy{pol}, cfg.HasShell)
			bound := boundary.Synthesize(intent)
			after := sim.Simulate([]solver.Policy{pol, bound}, cfg.HasShell)
			report := map[string]any{
				"agent": cfg.Name, "has_shell": cfg.HasShell, "read_only_claim": cfg.ReadOnly,
				"blast_radius_before": sim.BlastRadius(before), "findings_before": before,
				"blast_radius_after": sim.BlastRadius(after), "findings_after": after,
				"boundary": bound, "pass": sim.BlastRadius(before) < 50,
			}
			text, _ := json.MarshalIndent(report, "", "  ")
			reply(out, r.ID, map[string]any{"content": []any{map[string]any{"type": "text", "text": string(text)}}})
		default:
			if len(r.ID) > 0 {
				reply(out, r.ID, map[string]any{})
			}
		}
	}
	return sc.Err()
}
