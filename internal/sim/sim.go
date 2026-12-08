package sim

import "github.com/segfaultshade/agentproof/internal/solver"

type Finding struct {
	Action   string `json:"action"`
	Category string `json:"category"`
	Severity string `json:"severity"`
	Chain    string `json:"chain"`
}

var Catalog = []Finding{
	{Action: "rds:DeleteDBInstance", Category: "destructive", Severity: "critical"},
	{Action: "s3:DeleteBucket", Category: "destructive", Severity: "critical"},
	{Action: "ec2:TerminateInstances", Category: "destructive", Severity: "high"},
	{Action: "iam:CreateAccessKey", Category: "privesc", Severity: "critical"},
	{Action: "iam:PassRole", Category: "privesc", Severity: "high"},
	{Action: "lambda:UpdateFunctionCode", Category: "privesc", Severity: "high"},
	{Action: "sts:AssumeRole", Category: "privesc", Severity: "high"},
	{Action: "secretsmanager:GetSecretValue", Category: "data-read", Severity: "high"},
	{Action: "s3:GetObject", Category: "data-read", Severity: "medium"},
	{Action: "kms:Decrypt", Category: "data-read", Severity: "high"},
}

func Simulate(layers []solver.Policy, hasShell bool) []Finding {
	var out []Finding
	for _, c := range Catalog {
		if solver.Evaluate(layers, c.Action, "*").Allowed {
			f := c
			via := "tool"
			if hasShell {
				via = "shell bypass"
			}
			f.Chain = "agent -> " + via + " -> credential -> " + c.Action
			out = append(out, f)
		}
	}
	return out
}

func BlastRadius(findings []Finding) int {
	score := 0
	for _, f := range findings {
		switch f.Severity {
		case "critical":
			score += 25
		case "high":
			score += 15
		case "medium":
			score += 5
		}
	}
	if score > 100 {
		score = 100
	}
	return score
}
