package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/segfaultshade/agentproof/internal/benchmark"
	"github.com/segfaultshade/agentproof/internal/boundary"
	"github.com/segfaultshade/agentproof/internal/ingest"
	"github.com/segfaultshade/agentproof/internal/sim"
	"github.com/segfaultshade/agentproof/internal/solver"
	"github.com/segfaultshade/agentproof/internal/version"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--version" {
		fmt.Println("agentproof", version.Version)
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
	bound := boundary.Synthesize([]string{"s3:GetObject", "ec2:DescribeInstances"})
	after := sim.Simulate([]solver.Policy{pol, bound}, cfg.HasShell)
	report := map[string]any{
		"agent": cfg.Name, "has_shell": cfg.HasShell, "read_only_claim": cfg.ReadOnly,
		"blast_radius_before": sim.BlastRadius(before), "findings_before": before,
		"blast_radius_after": sim.BlastRadius(after), "findings_after": after,
		"boundary": bound,
	}
	out, _ := json.MarshalIndent(report, "", "  ")
	fmt.Println(string(out))
	if sim.BlastRadius(before) >= 50 {
		os.Exit(1)
	}
}
