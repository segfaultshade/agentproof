package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/segfaultshade/agentproof/internal/benchmark"
	"github.com/segfaultshade/agentproof/internal/boundary"
	"github.com/segfaultshade/agentproof/internal/ingest"
	"github.com/segfaultshade/agentproof/internal/mcpserver"
	"github.com/segfaultshade/agentproof/internal/report"
	"github.com/segfaultshade/agentproof/internal/sim"
	"github.com/segfaultshade/agentproof/internal/solver"
	"github.com/segfaultshade/agentproof/internal/version"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--version" {
		fmt.Println("agentproof", version.Version)
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "mcp" {
		if err := mcpserver.Serve(os.Stdin, os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, "mcp error:", err)
			os.Exit(2)
		}
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "benchmark" {
		dir := "benchmark/scenarios"
		if len(os.Args) > 2 {
			dir = os.Args[2]
		}
		r, err := benchmark.Run(dir)
		if err != nil {
			fmt.Fprintln(os.Stderr, "benchmark error:", err)
			os.Exit(2)
		}
		out, _ := json.MarshalIndent(r, "", "  ")
		fmt.Println(string(out))
		return
	}
	fs := flag.NewFlagSet("scan", flag.ExitOnError)
	config := fs.String("config", "", "MCP config path")
	policyPath := fs.String("policy", "", "IAM policy JSON path")
	intentFlag := fs.String("intent", "s3:GetObject,ec2:DescribeInstances", "comma-separated actions the agent is supposed to perform")
	format := fs.String("format", "json", "output format: json, sarif, text")
	threshold := fs.Int("threshold", 50, "blast radius at or above this fails with exit 1")
	_ = fs.Parse(os.Args[2:])
	cfg, err := ingest.ParseMCP(*config)
	if err != nil {
		fmt.Fprintln(os.Stderr, "config error:", err)
		os.Exit(2)
	}
	b, err := os.ReadFile(*policyPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "policy error:", err)
		os.Exit(2)
	}
	var pol solver.Policy
	if err := json.Unmarshal(b, &pol); err != nil {
		fmt.Fprintln(os.Stderr, "policy parse:", err)
		os.Exit(2)
	}
	before := sim.Simulate([]solver.Policy{pol}, cfg.HasShell)
	var intent []string
	for _, a := range splitComma(*intentFlag) {
		if a != "" {
			intent = append(intent, a)
		}
	}
	bound := boundary.Synthesize(intent)
	after := sim.Simulate([]solver.Policy{pol, bound}, cfg.HasShell)
	doc := map[string]any{
		"agent": cfg.Name, "has_shell": cfg.HasShell, "read_only_claim": cfg.ReadOnly,
		"blast_radius_before": sim.BlastRadius(before), "findings_before": before,
		"blast_radius_after": sim.BlastRadius(after), "findings_after": after,
		"boundary": bound,
	}
	switch *format {
	case "sarif":
		out, err := report.SARIF(before)
		if err != nil {
			fmt.Fprintln(os.Stderr, "sarif error:", err)
			os.Exit(2)
		}
		fmt.Println(string(out))
	case "text":
		fmt.Printf("AgentProof: %s shell=%v read-only-claim=%v\n", cfg.Name, cfg.HasShell, cfg.ReadOnly)
		fmt.Printf("Blast radius: %d before boundary, %d after\n", sim.BlastRadius(before), sim.BlastRadius(after))
		for _, f := range before {
			fmt.Printf("  [%s] %s (%s) %s\n", f.Severity, f.Action, f.Category, f.Chain)
		}
	default:
		out, _ := json.MarshalIndent(doc, "", "  ")
		fmt.Println(string(out))
	}
	if sim.BlastRadius(before) >= *threshold {
		os.Exit(1)
	}
}

func splitComma(s string) []string {
	var out []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == ',' {
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	return append(out, s[start:])
}
