package report

import (
	"encoding/json"

	"github.com/segfaultshade/agentproof/internal/sim"
)

func SARIF(findings []sim.Finding) ([]byte, error) {
	type result struct {
		RuleID  string `json:"ruleId"`
		Level   string `json:"level"`
		Message struct {
			Text string `json:"text"`
		} `json:"message"`
	}
	var results []result
	for _, f := range findings {
		var r result
		r.RuleID = "AGENTPROOF-" + f.Category
		r.Level = "warning"
		if f.Severity == "critical" || f.Severity == "high" {
			r.Level = "error"
		}
		r.Message.Text = f.Chain
		results = append(results, r)
	}
	doc := map[string]any{
		"version": "2.1.0",
		"$schema": "https://json.schemastore.org/sarif-2.1.0.json",
		"runs": []any{map[string]any{
			"tool":    map[string]any{"driver": map[string]any{"name": "AgentProof", "version": "0.1.0-dev"}},
			"results": results,
		}},
	}
	return json.MarshalIndent(doc, "", "  ")
}
