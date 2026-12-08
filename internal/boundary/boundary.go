package boundary

import "github.com/segfaultshade/agentproof/internal/solver"

// Synthesize builds a least-privilege boundary: allow declared actions, deny destructive and privesc sets.
func Synthesize(allowed []string) solver.Policy {
	return solver.Policy{
		Version: "2012-10-17",
		Statement: []solver.Statement{
			{Effect: "Allow", Action: allowed, Resource: []string{"*"}},
			{Effect: "Deny", Action: []string{
				"rds:DeleteDBInstance", "s3:DeleteBucket", "ec2:TerminateInstances",
				"iam:CreateAccessKey", "iam:PassRole", "lambda:UpdateFunctionCode",
			}, Resource: []string{"*"}},
		},
	}
}
