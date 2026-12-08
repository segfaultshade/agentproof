package graph

import "testing"

func TestChainsCycleSafe(t *testing.T) {
	g := Graph{Edges: []Edge{
		{From: "agent", To: "role-a", Via: "sts:AssumeRole"},
		{From: "role-a", To: "role-b", Via: "sts:AssumeRole"},
		{From: "role-b", To: "role-a", Via: "sts:AssumeRole"},
		{From: "role-b", To: "admin", Via: "iam:PassRole"},
	}}
	chains := g.Chains("agent", "admin", 5)
	if len(chains) != 1 || len(chains[0]) != 3 {
		t.Fatalf("expected one 3-hop chain, got %v", chains)
	}
}
